package services

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/mail"
	"strings"
	"time"

	"github.com/ChoKssa/war-asset/internal/database/models"
	"github.com/ChoKssa/war-asset/internal/database/repository"
	"github.com/ChoKssa/war-asset/internal/notify"
	"github.com/ChoKssa/war-asset/internal/xerrors"
	"github.com/golang-jwt/jwt/v5"
)

type AuthService struct {
	Repo *repository.Repository
	Mail *notify.Mailgun

	OTPSecret       []byte
	OTPTTL          time.Duration
	OTPMaxTries     uint
	JWTSecret       []byte
	JWTIssuer       string
	JWTTTL          time.Duration
	OTPPurposeLogin string
}

func normalizeEmail(s string) string {
	return strings.ToLower(strings.TrimSpace(s))
}

func (s *AuthService) RequestOTP(ctx context.Context, email, firstName, lastName string) error {
	email = normalizeEmail(email)

	if _, err := mail.ParseAddress(email); err != nil {
		return xerrors.New(xerrors.InvalidInput, "invalid email format")
	}

	code, err := generateOTP6()
	if err != nil {
		return xerrors.Wrap(xerrors.ServerErr, "failed to generate OTP", err)
	}

	now := time.Now().UTC()
	expires := now.Add(s.OTPTTL)
	hash := s.hashOTP(email, s.OTPPurposeLogin, code)

	otp := &models.AuthOTP{
		Email:     email,
		Purpose:   s.OTPPurposeLogin,
		CodeHash:  hash,
		FirstName: firstName,
		LastName:  lastName,
		ExpiresAt: expires,
		Tries:     0,
	}

	if err := s.Repo.InsertOTP(ctx, otp); err != nil {
		return xerrors.Wrap(xerrors.ServerErr, "failed to insert OTP", err)
	}

	return s.Mail.SendOTP(ctx, email, code)
}

func (s *AuthService) VerifyOTPAndIssueJWT(ctx context.Context, email, code string) (token string, expiresAt time.Time, user *models.User, err error) {
	email = normalizeEmail(email)
	code = strings.TrimSpace(code)

	now := time.Now().UTC()
	otp, err := s.Repo.GetLatestValidOTP(ctx, email, s.OTPPurposeLogin, now)
	if err != nil {
		if xerrors.Is(err, xerrors.OTPInvalid) {
			return "", time.Time{}, nil, xerrors.New(xerrors.OTPInvalid, "no valid OTP found")
		}
		return "", time.Time{}, nil, err
	}

	if otp.Tries >= s.OTPMaxTries {
		return "", time.Time{}, nil, xerrors.New(xerrors.OTPTooMany, "OTP max tries exceeded")
	}

	expected := s.hashOTP(email, s.OTPPurposeLogin, code)
	if !hmac.Equal([]byte(expected), []byte(otp.CodeHash)) {
		_ = s.Repo.IncrementOTPTries(ctx, otp.ID)
		return "", time.Time{}, nil, xerrors.New(xerrors.OTPInvalid, "invalid OTP code")
	}

	// Mark used
	usedAt := now
	if err := s.Repo.MarkOTPUsed(ctx, otp.ID, usedAt); err != nil {
		return "", time.Time{}, nil, xerrors.Wrap(xerrors.ServerErr, "failed to mark OTP used", err)
	}

	// Ensure user exists
	u, err := s.Repo.GetOrCreateUserByEmail(ctx, email, otp.FirstName, otp.LastName)
	if err != nil {
		return "", time.Time{}, nil, err
	}

	// Issue JWT
	expiresAt = now.Add(s.JWTTTL)
	j := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"iss":        s.JWTIssuer,
		"sub":        fmt.Sprintf("%d", u.ID),
		"email":      u.Email,
		"first_name": u.FirstName,
		"last_name":  u.LastName,
		"admin":      u.IsAdmin,
		"iat":        now.Unix(),
		"exp":        expiresAt.Unix(),
	})

	signed, err := j.SignedString(s.JWTSecret)
	if err != nil {
		return "", time.Time{}, nil, err
	}

	return signed, expiresAt, u, nil
}

func (s *AuthService) hashOTP(email, purpose, code string) string {
	// HMAC-SHA256(secret, email|purpose|code)
	mac := hmac.New(sha256.New, s.OTPSecret)
	mac.Write([]byte(email))
	mac.Write([]byte("|"))
	mac.Write([]byte(purpose))
	mac.Write([]byte("|"))
	mac.Write([]byte(code))
	return hex.EncodeToString(mac.Sum(nil))
}

func generateOTP6() (string, error) {
	// 6 digits, crypto secure
	var b [4]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", xerrors.Wrap(xerrors.ServerErr, "failed to generate random bytes", err)
	}
	n := (uint32(b[0])<<24 | uint32(b[1])<<16 | uint32(b[2])<<8 | uint32(b[3])) % 1000000
	return fmt.Sprintf("%06d", n), nil
}

package handlers

import (
	"net/http"
	"time"

	"github.com/ChoKssa/war-asset/internal/api/dto"
	"github.com/ChoKssa/war-asset/internal/services"
	"github.com/ChoKssa/war-asset/internal/xerrors"
	"github.com/gin-gonic/gin"
)

type AuthHandlers struct {
	svc *services.Services
}

func NewAuthHandlers(svc *services.Services) *AuthHandlers {
	return &AuthHandlers{svc: svc}
}

func (h *AuthHandlers) RequestOTP(c *gin.Context) {
	var body dto.OtpRequestBody
	if err := c.ShouldBindJSON(&body); err != nil {
		xerrors.RespondError(c, xerrors.Wrap(xerrors.InvalidInput, "invalid input", err))
		return
	}
	if err := h.svc.Auth.RequestOTP(c.Request.Context(), body.Email, body.FirstName, body.LastName); err != nil {
		xerrors.RespondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *AuthHandlers) VerifyOTP(c *gin.Context) {
	var body dto.OtpVerifyBody
	if err := c.ShouldBindJSON(&body); err != nil {
		xerrors.RespondError(c, xerrors.Wrap(xerrors.InvalidInput, "invalid input", err))
		return
	}

	token, exp, user, err := h.svc.Auth.VerifyOTPAndIssueJWT(c.Request.Context(), body.Email, body.OTP)
	if err != nil {
		xerrors.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"token":      token,
		"expires_at": exp.Format(time.RFC3339),
		"user": gin.H{
			"id":         user.ID,
			"email":      user.Email,
			"first_name": user.FirstName,
			"last_name":  user.LastName,
			"admin":      user.IsAdmin,
		},
	})
}

func (h *AuthHandlers) AuthMe(c *gin.Context) {
	uid, _ := c.Get("user_id")
	email, _ := c.Get("user_email")
	firstName, _ := c.Get("user_first_name")
	lastName, _ := c.Get("user_last_name")
	admin := c.GetBool("user_admin")

	c.JSON(http.StatusOK, gin.H{
		"user": gin.H{
			"id":         uid,
			"email":      email,
			"first_name": firstName,
			"last_name":  lastName,
			"admin":      admin,
		},
	})
}

package middleware

import (
	"strconv"
	"strings"

	"github.com/ChoKssa/war-asset/internal/xerrors"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

type JWTVerifier struct {
	Secret []byte
	Issuer string
}

func (v *JWTVerifier) JWTMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		raw := strings.TrimSpace(c.GetHeader("Authorization"))
		if raw == "" {
			xerrors.RespondError(c, xerrors.New(xerrors.Unauthorized, "authorization header missing"))
			c.Abort()
			return
		}
		// Accept "Bearer <token>"
		if strings.HasPrefix(strings.ToUpper(raw), "BEARER ") {
			raw = strings.TrimSpace(raw[7:])
		}
		if raw == "" {
			xerrors.RespondError(c, xerrors.New(xerrors.Unauthorized, "authorization header missing"))
			c.Abort()
			return
		}

		tok, err := jwt.Parse(raw, func(token *jwt.Token) (any, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, jwt.ErrTokenSignatureInvalid
			}
			return v.Secret, nil
		}, jwt.WithIssuer(v.Issuer))

		if err != nil || tok == nil || !tok.Valid {
			xerrors.RespondError(c, xerrors.New(xerrors.Unauthorized, "invalid token"))
			c.Abort()
			return
		}

		claims, ok := tok.Claims.(jwt.MapClaims)
		if !ok {
			xerrors.RespondError(c, xerrors.New(xerrors.Unauthorized, "invalid token claims"))
			c.Abort()
			return
		}

		sub, _ := claims["sub"].(string)
		uid, err := strconv.ParseUint(sub, 10, 64)
		if err != nil || uid == 0 {
			xerrors.RespondError(c, xerrors.New(xerrors.Unauthorized, "invalid token claims"))
			c.Abort()
			return
		}

		c.Set("user_id", uint(uid))
		c.Set("user_email", claims["email"])
		c.Set("user_first_name", claims["first_name"])
		c.Set("user_last_name", claims["last_name"])
		c.Set("user_admin", claims["admin"])
		c.Next()
	}
}

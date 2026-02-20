package xerrors

import (
	"errors"
	"net/http"
	"os"
	"time"

	"github.com/ChoKssa/war-asset/internal/logging"
	"github.com/gin-gonic/gin"
)

var (
	ErrInvalidToken  = New(InvalidToken, "Invalid token")
	ErrNotFound      = New(NotFound, "Resource not found")
	ErrUnauthorized  = New(Unauthorized, "Unauthorized access")
	ErrInvalidInput  = New(InvalidInput, "Invalid input")
	ErrServer        = New(ServerErr, "Server error")
	ErrAlreadyExists = New(AlreadyExists, "Resource already exists")
)

type ErrorResponse struct {
	Error   ErrorCode `json:"error"`
	Message string    `json:"message,omitempty"`
}

func safeErrorString(err error) string {
	if err != nil {
		return err.Error()
	}
	return ""
}

func AppErrToStatus(code ErrorCode) int {
	switch code {
	case InvalidRequest, InvalidInput:
		return http.StatusBadRequest
	case InvalidToken, InvalidCredentials, Unauthorized, AlreadyExists:
		return http.StatusUnauthorized
	case Forbidden:
		return http.StatusForbidden
	case NotFound:
		return http.StatusNotFound
	case Conflict:
		return http.StatusConflict
	case TooManyRequests:
		return http.StatusTooManyRequests
	case OTPInvalid:
		return http.StatusUnauthorized
	case OTPTooMany:
		return http.StatusTooManyRequests
	default:
		return http.StatusInternalServerError
	}
}

func RespondError(ctx *gin.Context, err error) {
	var appErr *AppError
	if !errors.As(err, &appErr) {
		appErr = Wrap(ServerErr, "internal server error", err)
	}

	requestID, _ := ctx.Get("request_id")
	userID, _ := ctx.Get("user_id")
	status := AppErrToStatus(appErr.Code)

	logging.LogSystemEvent(
		logging.LevelError,
		"API ERROR",
		"xerrors.RespondError",
		logging.Fields{
			"type":       "request",
			"time":       time.Now().Format(time.RFC3339),
			"request_id": requestID,
			"user_id":    userID,
			"method":     ctx.Request.Method,
			"path":       ctx.Request.URL.Path,
			"full_path":  ctx.FullPath(),
			"ip":         ctx.ClientIP(),
			"proxy_ip":   ctx.Request.RemoteAddr,
			"user_agent": ctx.Request.UserAgent(),
			"status":     status,
			"code":       appErr.Code,
			"error":      safeErrorString(appErr.Err),
			"message":    appErr.Message,
		},
	)

	resp := ErrorResponse{
		Error: appErr.Code,
	}

	if env := os.Getenv("ENV"); env == "dev" || env == "local" {
		resp.Message = appErr.Message
	}

	ctx.JSON(status, resp)
	ctx.Abort()
}

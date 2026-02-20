package utils

import (
	"github.com/ChoKssa/war-asset/internal/xerrors"
	"github.com/gin-gonic/gin"
)

func UserID(c *gin.Context) (uint, error) {
	v, ok := c.Get("user_id")
	if !ok {
		return 0, xerrors.New(xerrors.Unauthorized, "user_id not found in context")
	}
	uid, ok := v.(uint)
	if ok {
		return uid, nil
	}
	// si ton middleware met un float64/int, adapte ici
	if i, ok := v.(int); ok && i > 0 {
		return uint(i), nil
	}
	return 0, xerrors.New(xerrors.Unauthorized, "user_id is not a uint or int")
}

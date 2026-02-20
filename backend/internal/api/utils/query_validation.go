package utils

import (
	"strconv"
	"strings"

	"github.com/ChoKssa/war-asset/internal/xerrors"
	"github.com/gin-gonic/gin"
)

func ParseLimit(c *gin.Context, def, max int) (int, bool) {
	v := strings.TrimSpace(c.Query("limit"))
	if v == "" {
		return def, true
	}
	n, err := strconv.Atoi(v)
	if err != nil || n <= 0 || n > max {
		xerrors.RespondError(c, xerrors.New(xerrors.InvalidInput, "invalid limit"))
		return 0, false
	}
	return n, true
}

func ParseOffset(c *gin.Context, def int) (int, bool) {
	v := strings.TrimSpace(c.Query("offset"))
	if v == "" {
		return def, true
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < 0 {
		xerrors.RespondError(c, xerrors.New(xerrors.InvalidInput, "invalid offset"))
		return 0, false
	}
	return n, true
}

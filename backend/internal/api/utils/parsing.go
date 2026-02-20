package utils

import (
	"strconv"

	"github.com/ChoKssa/war-asset/internal/xerrors"
	"github.com/gin-gonic/gin"
)

func ParseUintParam(c *gin.Context, name string, out *uint) error {
	s := c.Param(name)
	v, err := strconv.ParseUint(s, 10, 64)
	if err != nil || v == 0 {
		return xerrors.New(xerrors.InvalidInput, "invalid "+name)
	}
	*out = uint(v)
	return nil
}

func ParseUint64(s string) (uint64, error) {
	v, err := strconv.ParseUint(s, 10, 64)
	if err != nil {
		return 0, xerrors.New(xerrors.InvalidInput, "invalid uint64: "+s)
	}
	return v, nil
}

func StrconvFormatUint(v uint64) string {
	return strconv.FormatUint(v, 10)
}

func ParsePagination(c *gin.Context) (limit, offset int) {
	limitStr := c.DefaultQuery("limit", "50")
	offsetStr := c.DefaultQuery("offset", "0")

	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit <= 0 || limit > 200 {
		limit = 50
	}

	offset, err = strconv.Atoi(offsetStr)
	if err != nil || offset < 0 {
		offset = 0
	}

	return limit, offset
}

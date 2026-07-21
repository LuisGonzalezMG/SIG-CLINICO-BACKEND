package utils

import (
	"strconv"

	"github.com/gin-gonic/gin"
)

func ParseUint32Param(c *gin.Context, name string) (uint32, error) {
	value, err := strconv.ParseUint(c.Param(name), 10, 32)
	if err != nil {
		return 0, err
	}
	return uint32(value), nil
}

func ParseUint64Param(c *gin.Context, name string) (uint64, error) {
	return strconv.ParseUint(c.Param(name), 10, 64)
}

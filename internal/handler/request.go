package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"
)

const (
	defaultLimit = 20
	maxLimit     = 100
)

// paramID reads the :id path parameter, writing a 422 when it is invalid.
func paramID(c *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		writeValidationError(c, map[string]string{"id": "must be a positive integer"})
		return 0, false
	}
	return id, true
}

// pagination reads ?limit= and ?offset=, writing a 422 when they are invalid.
func pagination(c *gin.Context) (limit, offset int, ok bool) {
	errs := map[string]string{}
	limit, err := strconv.Atoi(c.DefaultQuery("limit", strconv.Itoa(defaultLimit)))
	if err != nil || limit < 1 || limit > maxLimit {
		errs["limit"] = "must be between 1 and " + strconv.Itoa(maxLimit)
	}
	offset, err = strconv.Atoi(c.DefaultQuery("offset", "0"))
	if err != nil || offset < 0 {
		errs["offset"] = "must be 0 or greater"
	}
	if len(errs) > 0 {
		writeValidationError(c, errs)
		return 0, 0, false
	}
	return limit, offset, true
}

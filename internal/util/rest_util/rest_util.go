package rest_util

import (
	"gurmeli_api/internal/api/api_error"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/labstack/echo/v4"
)

func GetOffSetSizeFromParams(c echo.Context) (int, int) {
	pageStr := c.QueryParam("page")

	page, err := strconv.Atoi(pageStr)
	if err != nil || page < 1 {
		page = 1
	}

	size := GetSizeFromParams(&c)

	offset := (page - 1) * size

	return offset, size
}

func GetSizeFromParams(c *echo.Context) int {
	sizeStr := (*c).QueryParam("size")

	size, err := strconv.Atoi(sizeStr)
	if err != nil || size < 0 {
		size = 10
	}

	return size
}

func GetUUIDQueryParamFromContext(c echo.Context, param string) (pgtype.UUID, error) {
	p := c.QueryParam(param)

	var u pgtype.UUID
	err := u.Scan(p)

	if p == "" || err != nil {
		return u, api_error.ErrInvalidParams
	}

	return u, nil
}

func GetUUIDParamFromContext(c echo.Context, param string) (pgtype.UUID, error) {
	p := c.Param(param)
	var u pgtype.UUID
	err := u.Scan(p)

	if p == "" || err != nil {
		return u, api_error.ErrInvalidParams
	}

	return u, nil
}

func GetQueryParamFromContext(c echo.Context, param string) (string, error) {
	p := c.QueryParam(param)

	if p == "" {
		return "", api_error.ErrInvalidParams
	}

	return p, nil
}

func GetParamFromContext(c echo.Context, param string) (string, error) {
	p := c.Param(param)

	if p == "" {
		return "", api_error.ErrInvalidParams
	}

	return p, nil
}

func GetDateQueryParamFromContext(c echo.Context, param string, nillable bool) (*time.Time, error) {
	dateStr := c.QueryParam(param)

	if dateStr == "" {
		if nillable {
			return nil, nil
		}

		return nil, api_error.ErrInvalidParams
	}

	date, err := time.Parse(time.DateOnly, dateStr)

	if err != nil {
		return nil, api_error.ErrInvalidParams
	}

	return &date, nil
}

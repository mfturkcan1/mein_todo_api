package api

import (
	"mein_todo_api/internal/api/api_error"
	"net/http"

	"github.com/labstack/echo/v4"
)

const OkMessage = "OK"

type ServerResponse struct {
	Message string `json:"message"`
	Status  int    `json:"status"`
	Code    int    `json:"code"`
	Data    any    `json:"data"`
	Success bool   `json:"success"`
}

type ServerGenericResponse[T any] struct {
	Message string `json:"message"`
	Status  int    `json:"status"`
	Code    int    `json:"code"`
	Data    T      `json:"data"`
	Success bool   `json:"success"`
}

func ServerResponseFromGenericData[T any](data T, status int) ServerGenericResponse[T] {
	return ServerGenericResponse[T]{
		Data:    data,
		Status:  status,
		Message: OkMessage,
		Success: true,
	}
}

func ServerResponseFromData(data any, status int) ServerResponse {
	return ServerResponse{
		Data:    data,
		Status:  status,
		Message: OkMessage,
		Success: true,
	}
}

func ServerResponseFromError(err error) ServerResponse {
	if err == nil {
		err = echo.ErrInternalServerError
	}

	code, status, fe := api_error.GetCodeStatusFromError(err)

	response := ServerResponse{
		Message: err.Error(),
		Status:  status,
		Code:    code,
		Success: false,
		Data:    fe,
	}

	return response
}

func EchoResponseFromError(c *echo.Context, err error) error {
	resp := ServerResponseFromError(err)
	return (*c).JSON(resp.Status, resp)
}

func EchoResponseFromData(c *echo.Context, data any, status int) error {
	resp := ServerResponseFromData(data, status)

	return (*c).JSON(status, resp)
}

func EchoResponseFromGenericData[T any](c *echo.Context, data T, status int) error {
	resp := ServerResponseFromGenericData[T](data, status)

	return (*c).JSON(status, resp)
}

func EchoResponseFromEmpty(c *echo.Context, status int) error {
	resp := ServerResponseFromData(nil, status)

	return (*c).JSON(status, resp)
}

func OKEchoResponseFromData(c *echo.Context, data any) error {
	return EchoResponseFromData(c, data, http.StatusOK)
}

func OKEchoResponseFromGenericData[T any](c *echo.Context, data T) error {
	return EchoResponseFromGenericData(c, data, http.StatusOK)
}

func JwtErrorHandler(c echo.Context, err error) error {
	return EchoResponseFromError(&c, err)
}

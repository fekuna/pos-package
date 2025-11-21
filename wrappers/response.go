package wrappers

import (
	"github.com/labstack/echo/v4"
)

type ApiResponse struct {
	Status      int    `json:"status"`
	Message     string `json:"message"`
	MessageCode string `json:"message_code"`
	Data        any    `json:"data"`
	Meta        any    `json:"meta,omitempty"`
	Success     bool   `json:"success"`
}

func (wrapper *Wrapper) HttpSuccess(c echo.Context, status int, data any, meta any, messageCode string, messageTemplate map[string]string) error {
	response := ApiResponse{
		Status:      status,
		Message:     wrapper.Language.DetectLanguageAndLocalize(c.Request().Context(), messageCode, messageTemplate),
		MessageCode: messageCode,
		Data:        data,
		Meta:        meta,
		Success:     true,
	}

	return c.JSON(status, response)
}

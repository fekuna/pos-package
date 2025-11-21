package utils

import (
	"encoding/json"
	"net/http"
	"strconv"

	appErrors "github.com/fekuna/pos-package/app_errors"
	"github.com/fekuna/pos-package/languages"
	"github.com/fekuna/pos-package/wrappers"
	"github.com/labstack/echo/v4"
	grpcStatus "google.golang.org/grpc/status"
)

func EchoDefaultHTTPError(lang languages.LanguageInterface) echo.HTTPErrorHandler {
	return func(err error, c echo.Context) {
		if c.Response().Committed {
			return
		}

		if appErr, ok := err.(*appErrors.HttpError); ok {
			c.JSON(appErr.Status, wrappers.ApiResponse{
				Status:      appErr.Status,
				Message:     lang.DetectLanguageAndLocalize(c.Request().Context(), appErr.MessageCode, appErr.MessageTemplate),
				MessageCode: appErr.MessageCode,
				Data:        nil,
				Success:     false,
			})
			return
		} else if he, ok := err.(*echo.HTTPError); ok {
			code := he.Code
			_ = c.JSON(code, wrappers.ApiResponse{
				Status:  code,
				Message: he.Message.(string),
				Data:    nil,
				Success: false,
			})
			return
		} else if st, ok := grpcStatus.FromError(err); ok {
			status := GrpcCodeToHttpCode(st.Code())
			msgCode := strconv.Itoa(status)
			msg := st.Message()

			var grpcResponse wrappers.GrpcResponse
			if json.Unmarshal([]byte(msg), &grpcResponse) == nil {
				if grpcResponse.Message != "" {
					msg = grpcResponse.Message
				}
				if grpcResponse.MessageCode != "" {
					msgCode = grpcResponse.MessageCode
				}
			}

			c.JSON(status, wrappers.ApiResponse{
				Status:      status,
				Message:     msg,
				MessageCode: msgCode,
				Data:        nil,
				Success:     false,
			})

			return

		} else {
			_ = c.JSON(http.StatusInternalServerError, wrappers.ApiResponse{
				Status:  http.StatusInternalServerError,
				Message: lang.DetectLanguageAndLocalize(c.Request().Context(), "500.1", nil),
				Data:    nil,
				Success: false,
			})
		}
	}
}

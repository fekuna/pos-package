package utils

import (
	"reflect"

	"github.com/labstack/echo/v4"
)

// Get request id from echo context
func GetRequestID(c echo.Context) string {
	return c.Response().Header().Get(echo.HeaderXRequestID)
}

// Read request body and validate
func ReadRequest(ctx echo.Context, request interface{}) error {
	if err := ctx.Bind(request); err != nil {
		return err
	}

	hideLogs := ExtractHideLoggingFields(request)
	ctx.Set("hideLogs", hideLogs)

	return validate.StructCtx(ctx.Request().Context(), request)
}

func ExtractHideLoggingFields(v interface{}) map[string]bool {
	result := make(map[string]bool)
	val := reflect.ValueOf(v)
	typ := reflect.TypeOf(v)

	if val.Kind() == reflect.Ptr {
		val = val.Elem()
		typ = typ.Elem()
	}

	if val.Kind() != reflect.Struct {
		return result
	}

	for i := 0; i < val.NumField(); i++ {
		field := typ.Field(i)
		value := val.Field(i)

		jsonTag := field.Tag.Get("json")
		hideTag := field.Tag.Get("isHideLogging")

		if hideTag == "true" && jsonTag != "" {
			name := jsonTag
			if idx := len(name); idx > 0 {
				if commaIdx := findComma(name); commaIdx != -1 {
					name = name[:commaIdx]
				}
			}
			result[name] = true
		}

		if value.Kind() == reflect.Struct {
			nested := ExtractHideLoggingFields(value.Interface())
			for k, v := range nested {
				result[k] = v
			}
		}
		if value.Kind() == reflect.Ptr && !value.IsNil() && value.Elem().Kind() == reflect.Struct {
			nested := ExtractHideLoggingFields(value.Interface())
			for k, v := range nested {
				result[k] = v
			}
		}
	}

	return result
}

func findComma(s string) int {
	for i, c := range s {
		if c == ',' {
			return i
		}
	}
	return -1
}

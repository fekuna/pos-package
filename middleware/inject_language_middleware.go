package middlewares

import (
	"context"

	"github.com/fekuna/pos-package/languages"
	"github.com/labstack/echo/v4"
)

func AcceptLanguageMiddleware(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		lang := c.Request().Header.Get("Accept-Language")
		if lang == "" {
			lang = "en"
		}

		oldCtx := c.Request().Context()

		newCtx := context.WithValue(oldCtx, languages.AcceptLanguageKey, lang)

		c.SetRequest(c.Request().WithContext(newCtx))

		return next(c)
	}
}

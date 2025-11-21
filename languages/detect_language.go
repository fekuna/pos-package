package languages

import (
	"context"

	"github.com/nicksnyder/go-i18n/v2/i18n"
	"google.golang.org/grpc/metadata"
)

type CtxKey string

const (
	AcceptLanguageKey CtxKey = "Accept-Language"
)

type LanguageInterface interface {
	DetectLanguageAndLocalize(ctx context.Context, messageId string, templateData map[string]string) string
	DetectLanguageAndLocalizeGrpc(ctx context.Context, messageCode string, messageTemplate map[string]string) string
}

type multiLanguage struct {
	bundle *i18n.Bundle
}

func NewMultiLanguageInterface(bundle *i18n.Bundle) LanguageInterface {
	return &multiLanguage{
		bundle: bundle,
	}
}

func (ml *multiLanguage) DetectLanguageAndLocalize(ctx context.Context, messageId string, templateData map[string]string) string {
	acceptLanguage := GetAcceptLanguage(ctx)

	localizer := i18n.NewLocalizer(ml.bundle, acceptLanguage)
	msg, err := localizer.Localize(&i18n.LocalizeConfig{
		MessageID:    messageId,
		TemplateData: templateData,
	})

	if err != nil {
		return messageId
	}
	return msg
}

func (ml *multiLanguage) DetectLanguageAndLocalizeGrpc(ctx context.Context, messageCode string, messageTemplate map[string]string) string {
	defaultLang := "en"

	if md, ok := metadata.FromIncomingContext(ctx); ok {
		if langs := md.Get("accept-language"); len(langs) > 0 {
			defaultLang = langs[0]
		}
	}

	localizer := i18n.NewLocalizer(ml.bundle, defaultLang)
	msg, err := localizer.Localize(&i18n.LocalizeConfig{
		MessageID:    messageCode,
		TemplateData: messageTemplate,
	})

	if err != nil {
		return messageCode
	}

	return msg
}

func GetAcceptLanguage(ctx context.Context) string {
	if val, ok := ctx.Value(AcceptLanguageKey).(string); ok && val != "" {
		return val
	}
	return "en"
}

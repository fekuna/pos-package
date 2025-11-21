package interceptor

import (
	"context"

	"github.com/fekuna/pos-package/languages"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

func AcceptLanguageInterceptor(defaultLang string) grpc.UnaryClientInterceptor {
	return func(
		ctx context.Context,
		method string,
		req, reply interface{},
		cc *grpc.ClientConn,
		invoker grpc.UnaryInvoker,
		opts ...grpc.CallOption,
	) error {
		md, ok := metadata.FromOutgoingContext(ctx)
		if !ok {
			md = metadata.New(nil)
		}

		if _, exists := md[string(languages.AcceptLanguageKey)]; !exists {
			if lang, ok := ctx.Value(languages.AcceptLanguageKey).(string); ok && lang != "" {
				md.Append(string(languages.AcceptLanguageKey), lang)
			} else {
				md.Append(string(languages.AcceptLanguageKey), defaultLang)

			}
		}

		ctx = metadata.NewOutgoingContext(ctx, md)
		return invoker(ctx, method, req, reply, cc, opts...)
	}
}

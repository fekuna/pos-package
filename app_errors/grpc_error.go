package appErrors

import "google.golang.org/grpc/codes"

type GrpcError struct {
	Code            codes.Code        `json:"status"`
	MessageCode     string            `json:"message_code"`
	MessageTemplate map[string]string `json:"message_template"`
	Err             error             `json:"-"`
}

func (e *GrpcError) Error() string {
	if e.Err != nil {
		return e.Err.Error()
	}

	return e.MessageCode
}

func NewGrpcError(err error, code codes.Code, messageCode string, messageTemplate map[string]string) *GrpcError {
	return &GrpcError{
		Code:            code,
		MessageCode:     messageCode,
		MessageTemplate: messageTemplate,
		Err:             err,
	}
}

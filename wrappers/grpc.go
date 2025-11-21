package wrappers

import "google.golang.org/grpc/codes"

type GrpcResponse struct {
	Code        codes.Code `json:"code"`
	Message     string     `json:"message"`
	MessageCode string     `json:"message_code"`
	Err         *string    `json:"err"`
	Data        any        `json:"data"`
	Success     bool       `json:"success"`
}

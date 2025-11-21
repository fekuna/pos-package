package appErrors

type HttpError struct {
	Status          int               `json:"status"`
	MessageCode     string            `json:"message_code"`
	MessageTemplate map[string]string `json:"message_template"`
	Err             error             `json:"-"`
}

func (e *HttpError) Error() string {
	if e.Err != nil {
		return e.Err.Error()
	}

	return e.MessageCode
}

func NewHttpError(err error, status int, messageCode string, messageTemplate map[string]string) *HttpError {
	return &HttpError{
		Status:          status,
		MessageCode:     messageCode,
		MessageTemplate: messageTemplate,
		Err:             err,
	}
}

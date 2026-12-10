package core

import (
	"fmt"

	"github.com/amp-labs/connectors/common/interpreter"
)

var errorFormats = interpreter.NewFormatSwitch( // nolint:gochecknoglobals
	[]interpreter.FormatTemplate{
		{
			MustKeys: []string{"code"},
			Template: func() interpreter.ErrorDescriptor { return &ResponseErrorTemplate{} },
		},
	}...,
)

type ResponseErrorTemplate struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func (r ResponseErrorTemplate) CombineErr(base error) error {
	return fmt.Errorf("%w: %w", base, ResponseError(r))
}

type ResponseError struct {
	Code    int
	Message string
}

func (r ResponseError) Error() string {
	return fmt.Sprintf("error code (%v): %v", r.Code, r.Message)
}

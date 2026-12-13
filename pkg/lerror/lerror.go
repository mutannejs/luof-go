package lerror

import (
	"github.com/mutannejs/luof-go/pkg/li18n"
)

type MsgErrors struct {
	Message *li18n.Message
	Errors []*li18n.Message
}

func (m *MsgErrors) GetMessage() *li18n.Message {
	return m.Message
}

func (m *MsgErrors) GetErrors() []*li18n.Message {
	return m.Errors
}

type ValueError struct {
	code int
	errors []MsgErrors
}

func NewValueError() *ValueError {
	return &ValueError{
		code: INTERNAL_SERVER_ERROR,
		errors: make([]MsgErrors, 0)}
}

func (v *ValueError) GetCode() int {
	return v.code
}

func (v *ValueError) GetErrors() []MsgErrors {
	return v.errors
}

func (v *ValueError) AppendErr(msg *li18n.Message, errors ...*li18n.Message) {
	var errs []*li18n.Message

	if errors != nil {
		errs = errors
	} else {
		errs = make([]*li18n.Message, 0)
	}

	var mE = MsgErrors{msg, errs}
	v.errors = append(v.errors, mE)
}

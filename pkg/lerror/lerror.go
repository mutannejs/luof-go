package lerror

import (
	"github.com/mutannejs/luof-go/pkg/li18n"
)

type MsgErrors struct {
	Message *li18n.Message `json:"message"`
	Errors []*li18n.Message `json:"errors"`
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

	if v.errors == nil {
		v.errors = []MsgErrors{mE}
	} else {
		v.errors = append(v.errors, mE)
	}
}

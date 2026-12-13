package ltests

type TranslatedMsgErrors struct {
	Message string `json:"message"`
	Errors []string `json:"errors"`
}

func (m *TranslatedMsgErrors) GetMessage() string {
	return m.Message
}

func (m *TranslatedMsgErrors) GetErrors() []string {
	return m.Errors
}

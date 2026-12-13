package ltests

import (
	"github.com/mutannejs/luof-go/pkg/lerror"
)

func GetMsgError(vErr *lerror.ValueError) string {
	return vErr.GetErrors()[0].GetMessage().ErrMessage.Error()
}

func GetMsgI18nError(vErr *lerror.ValueError) string {
	return vErr.GetErrors()[0].GetMessage().I18nMessage.Other
}

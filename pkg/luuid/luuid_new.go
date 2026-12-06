//go:build !luuid_error

package luuid

import (
	"github.com/google/uuid"
	"github.com/nicksnyder/go-i18n/v2/i18n"
)

func New() (uid uuid.UUID, err *i18n.Message) {
	defer func() {
		if r := recover(); r != nil {
			err = UUID_ERROR_NEW
		}
	}()
	uid = uuid.New()
	return
}

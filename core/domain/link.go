package domain

import (
	"time"

	"github.com/mutannejs/luof-go/pkg/lerror"
	"github.com/mutannejs/luof-go/pkg/li18n"
	"github.com/mutannejs/luof-go/pkg/luuid"

	"github.com/google/uuid"
	"github.com/nicksnyder/go-i18n/v2/i18n"
)

var (
	LINK_ERROR_NEW = &i18n.Message{
		ID: "LINK_ERROR_NEW",
		Other: "error instantiate new link",
	}
	LINK_NOT_EXISTS = &i18n.Message{
		ID: "LINK_NOT_EXISTS",
		Other: "the searched link does not exist",
	}
)

type Link struct {
	uid uuid.UUID
	Url string
	Name string
	Description Description
	CreatedAt time.Time
	UpdatedAt time.Time
}

func (l Link) GetUid() uuid.UUID {
	return l.uid
}

func (l *Link) SetUid(uid uuid.UUID) {
	l.uid = uid
}

func NewLink(
	url string,
	name string,
	contentDescription string,
	useMarkdown bool,
) (link Link, vError *lerror.ValueError) {
	var uid uuid.UUID
	var i18nErr *i18n.Message

	uid, i18nErr = luuid.New()
	if i18nErr != nil {
		vError = lerror.GetInternals(
			LINK_ERROR_NEW,
			li18n.NewI18nMessage(i18nErr))
		return
	}

	var createdAt time.Time = time.Now()
	var updatedAt time.Time
	var description = Description{contentDescription, useMarkdown}
	link = Link{uid, url, name, description, createdAt, updatedAt}

	return
}

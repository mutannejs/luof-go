package domain

import (
	"github.com/nicksnyder/go-i18n/v2/i18n"
)

var (
	ALREADY_BELONGS = &i18n.Message{
		ID: "ALREADY_BELONGS",
		One: "the link already belongs to the category",
	}
	HAS_LINKS = &i18n.Message{
		ID: "HAS_LINKS",
		One: "the category cannot be deleted because it has links",
	}
	NOT_BELONGS = &i18n.Message{
		ID: "NOT_BELONGS",
		One: "the link does not belong to the category",
	}
)

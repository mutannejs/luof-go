package domain

import (
	"github.com/nicksnyder/go-i18n/v2/i18n"
)

var (
	ALREADY_BELONGS = &i18n.Message{
		ID: "ALREADY_BELONGS",
		Other: "the link already belongs to the category",
	}
	HAS_LINKS = &i18n.Message{
		ID: "HAS_LINKS",
		Other: "the category cannot be deleted because it has links",
	}
	NOT_BELONGS = &i18n.Message{
		ID: "NOT_BELONGS",
		Other: "the link does not belong to the category",
	}
)

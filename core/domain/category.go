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
	ANCESTOR_NOT_BECOME_A_SUBCATEGORY = &i18n.Message{
		ID: "ANCESTOR_NOT_BECOME_A_SUBCATEGORY",
		Other: "one ancestral category of another cannot become a subcategory of it",
	}
	ARE_RELATED = &i18n.Message{
		ID: "ARE_RELATED",
		Other: "both categories are already related",
	}
	CANNOT_BE_A_SUBCATEGORY_OF_ITSELF = &i18n.Message{
		ID: "CANNOT_BE_A_SUBCATEGORY_OF_ITSELF",
		Other: "a category cannot be a subcategory of itself",
	}
	CATEGORY_ERROR_NEW = &i18n.Message{
		ID: "CATEGORY_ERROR_NEW",
		Other: "error instantiate new category",
	}
	CATEGORY_NOT_EXISTS = &i18n.Message{
		ID: "CATEGORY_NOT_EXISTS",
		Other: "the searched category does not exist",
	}
	CHILD_NOT_EXISTS = &i18n.Message{
		ID: "CHILD_NOT_EXISTS",
		Other: "the child category does not exist",
	}
	FATHER_NOT_EXISTS = &i18n.Message{
		ID: "FATHER_NOT_EXISTS",
		Other: "the father category does not exist",
	}
	IS_SUBCATEGORY = &i18n.Message{
		ID: "IS_SUBCATEGORY",
		Other: "the child is already subcategory of the father",
	}
	HAS_SUBCATEGORIES = &i18n.Message{
		ID: "HAS_SUBCATEGORIES",
		Other: "the category cannot be deleted because it has subcategories",
	}
	NOT_IS_SUBCATEGORY = &i18n.Message{
		ID: "NOT_IS_SUBCATEGORY",
		Other: "the child is not subcategory of the father",
	}
)

type Category struct {
	uid uuid.UUID
	Name string
	Description Description
	CreatedAt time.Time
	UpdatedAt time.Time
}

func (c Category) GetUid() uuid.UUID {
	return c.uid
}

func (l *Category) SetUid(uid uuid.UUID) {
	l.uid = uid
}

func NewCategory(
	name string,
	contentDescription string,
	useMarkdown bool,
) (category Category, vError *lerror.ValueError) {
	var uid uuid.UUID
	var i18nErr *i18n.Message

	uid, i18nErr = luuid.New()
	if i18nErr != nil {
		vError = lerror.GetInternals(
			CATEGORY_ERROR_NEW,
			li18n.NewI18nMessage(i18nErr))
		return
	}

	var createdAt time.Time = time.Now()
	var updatedAt time.Time
	var description = Description{contentDescription, useMarkdown}
	category = Category{uid, name, description, createdAt, updatedAt}

	return
}

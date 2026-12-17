package adapters

import (
	"github.com/mutannejs/luof-go/adapters/sqlite"
	"github.com/mutannejs/luof-go/adapters/sqlite/get_repositories"
	"github.com/mutannejs/luof-go/pkg/li18n"

	"github.com/nicksnyder/go-i18n/v2/i18n"
)

var (
	ENV_DB_NOT_FOUND = &i18n.Message{
		ID: "ENV_DB_NOT_FOUND",
		Other: "the 'DB' env var not found"}
	ENV_DB_INVALID = &i18n.Message{
		ID: "ENV_DB_INVALID",
		Other: "the 'DB' env var is invalid, it should be: sqlite"}
)

func GetRepositorySettings(
	env map[string]string,
) (values RepositorySettings, li18nErr *li18n.Message) {
	var db, exists = env["DB"]

	if !exists {
		li18nErr = li18n.NewI18nMessage(ENV_DB_NOT_FOUND)
		return
	}

	switch db {
		case "sqlite":
			values = RepositorySettings{
				GetConnection: sqlite.GetConnection,
				GetMigration: sqlite.GetMigration,
				GetRepositories: get_repositories.GetRepositories,
			}
		default: li18nErr = li18n.NewI18nMessage(ENV_DB_INVALID)
	}

	return
}

package sqlite

import (
	"database/sql"
	"os"

	"github.com/mutannejs/luof-go/pkg/li18n"
	"github.com/mutannejs/luof-go/pkg/lpath"
	"github.com/nicksnyder/go-i18n/v2/i18n"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database"
	"github.com/golang-migrate/migrate/v4/database/sqlite"
	"github.com/rs/zerolog/log"
	_ "modernc.org/sqlite"
)

var (
	SQLITE_DB_PATH_NOT_FOUND = &i18n.Message{
		ID: "SQLITE_DB_PATH_NOT_FOUND",
		Other: "the 'SQLITE_DB_PATH' env var not found"}
)

func GetConnection(
	env map[string]string,
	lodingDbMsg string,
) (db *sql.DB, li18nErr *li18n.Message) {
	var err error
	var absolutePath string

	path, exists := env["SQLITE_DB_PATH"]

	if !exists {
		li18nErr = li18n.NewI18nMessage(SQLITE_DB_PATH_NOT_FOUND)
		return
	}

	environmet, exists := env["ENV"]
	if exists {
		path += "." + environmet
	}
	path += ".sqlite"
	absolutePath = lpath.GetAbsolutetPath(path)

	if _, err = os.OpenFile(absolutePath, os.O_CREATE, 0644); err != nil {
		li18nErr = li18n.NewErrMessage(err)
		return
	}

	log.Info().Str("sqlite_db_path", path).Msg(lodingDbMsg)

	db, err = sql.Open("sqlite", absolutePath + "?_pragma=foreign_keys=true")

	if err != nil {
		li18nErr = li18n.NewErrMessage(err)
	}

	return;
}

func GetMigration(db *sql.DB) (m *migrate.Migrate, err error) {
	var driver database.Driver

	driver, err = sqlite.WithInstance(db, &sqlite.Config{})

	if err == nil {
		m, err = migrate.NewWithDatabaseInstance(
			"file://" + lpath.ROOT_PATH + "/migrations/sqlite",
			"sqlite", driver)
	}

	return
}

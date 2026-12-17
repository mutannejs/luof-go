package adapters

import (
	"database/sql"

	"github.com/mutannejs/luof-go/core/repository"
	"github.com/mutannejs/luof-go/pkg/li18n"

	"github.com/golang-migrate/migrate/v4"
)

type RepositorySettings struct {
	GetConnection func (map[string]string, string) (*sql.DB, *li18n.Message)
	GetMigration func (db *sql.DB) (m *migrate.Migrate, err error)
	GetRepositories func (db *sql.DB) repository.Repositories
}

type APISettings struct {
	StartServer func (map[string]string, repository.Repositories) error
}

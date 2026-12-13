package main

import (
	"database/sql"
	"errors"

	"github.com/mutannejs/luof-go/adapters"
	"github.com/mutannejs/luof-go/cmd/api/custom/custom_log"
	"github.com/mutannejs/luof-go/cmd/api/middleware"
	"github.com/mutannejs/luof-go/cmd/api/route"
	"github.com/mutannejs/luof-go/core/repository"
	"github.com/mutannejs/luof-go/pkg/lenv"
	"github.com/mutannejs/luof-go/pkg/li18n"
	"github.com/mutannejs/luof-go/pkg/lmigration"

	"github.com/labstack/echo/v4"
	"github.com/nicksnyder/go-i18n/v2/i18n"
	"github.com/rs/zerolog/log"
)

const (
	DEFAULT_PORT = "8123"
)

var (
	ERROR_LOADING_ENV = &i18n.Message{
		ID: "ERROR_LOADING_ENV",
		Other: "error loading env",
	}
	ENV_LOADED_SUCCESSFULLY = &i18n.Message{
		ID: "ENV_LOADED_SUCCESSFULLY",
		Other: "env loaded successfully in",
	}
	ERROR_LOADING_REPOSITORY = &i18n.Message{
		ID: "ERROR_LOADING_REPOSITORY",
		Other: "error loading repository",
	}
	REPOSITORY_LOADED_SUCCESSFULLY = &i18n.Message{
		ID: "REPOSITORY_LOADED_SUCCESSFULLY",
		Other: "repository loaded successfully",
	}
	ERROR_LOADING_DB = &i18n.Message{
		ID: "ERROR_LOADING_DB",
		Other: "error loading db",
	}
	DB_LOADED_SUCCESSFULLY = &i18n.Message{
		ID: "DB_LOADED_SUCCESSFULLY",
		Other: "db loaded successfully",
	}
	RUNNING_MIGRATIONS = &i18n.Message{
		ID: "RUNNING_MIGRATIONS",
		Other: "running migrations...",
	}
	ERROR_RUNNING_MIGRATIONS = &i18n.Message{
		ID: "ERROR_RUNNING_MIGRATIONS",
		Other: "error running migrations",
	}
	MIGRATIONS_COMPLETED_SUCCESSFULLY = &i18n.Message{
		ID: "MIGRATIONS_COMPLETED_SUCCESSFULLY",
		Other: "migrations completed successfully",
	}
	ERROR_START_SERVER_API = &i18n.Message{
		ID: "ERROR_START_SERVER_API",
		Other: "error start server api",
	}
)

func main() {
	var (
		bundle *i18n.Bundle
		env map[string]string
		err error
		db *sql.DB
		logLocalizer *i18n.Localizer
		repoSettings adapters.RepositorySettings
	)

	env, err = lenv.Load()

	bundle = li18n.GetBundle()
	logLocalizer = custom_log.GetLogLang(env, bundle)

	custom_log.SetConfig(env)

	if err != nil {
		log.Error().Err(err).Msg(logLocalizer.MustLocalizeMessage(ERROR_LOADING_ENV))
		return
	} else {
		log.Info().Msg(
			logLocalizer.MustLocalizeMessage(ENV_LOADED_SUCCESSFULLY) +
			" '" + env["ENV"] + "'")
	}

	repoSettings, err = adapters.GetRepositorySettings(env)

	if err != nil {
		log.Error().Err(err).Msg(
			logLocalizer.MustLocalizeMessage(ERROR_LOADING_REPOSITORY))
		return
	} else {
		log.Info().Msg(
			logLocalizer.MustLocalizeMessage(REPOSITORY_LOADED_SUCCESSFULLY))
	}

	db, err = repoSettings.GetConnection(env)

	if err != nil {
		log.Error().Err(err).Msg(logLocalizer.MustLocalizeMessage(ERROR_LOADING_DB))
		return
	} else {
		log.Info().Msg(logLocalizer.MustLocalizeMessage(DB_LOADED_SUCCESSFULLY))
		defer db.Close()
	}

	log.Info().Msg(logLocalizer.MustLocalizeMessage(RUNNING_MIGRATIONS))
	err = lmigration.Up(db, repoSettings.GetMigration)

	if err != nil && !errors.Is(err, lmigration.ErrNoChange) {
		log.Error().Err(err).Msg(
			logLocalizer.MustLocalizeMessage(ERROR_RUNNING_MIGRATIONS))
		return
	} else {
		log.Info().Msg(
			logLocalizer.MustLocalizeMessage(MIGRATIONS_COMPLETED_SUCCESSFULLY))
	}

	if startServer(
		env,
		repoSettings.GetRepositories(db),
		bundle,
		logLocalizer,
	) != nil {
		log.Error().Err(err).Msg(
			logLocalizer.MustLocalizeMessage(ERROR_START_SERVER_API))
	}
}

func startServer(
	env map[string]string,
	repositories repository.Repositories,
	bundle *i18n.Bundle,
	logLocalizer *i18n.Localizer,
) error {
	var address string

	if envPort, exists := env["SERVER_PORT"]; exists {
		address = ":" + envPort
	} else {
		address = ":" + DEFAULT_PORT
	}

	var e *echo.Echo = echo.New()

	e.HideBanner = true

	middleware.SetMiddleware(e, repositories, bundle, logLocalizer)
	route.SetRootRoutes(e)

	return e.Start(address)
}

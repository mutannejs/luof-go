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

func main() {
	var (
		bundle *i18n.Bundle
		env map[string]string
		err error
		db *sql.DB
		logLang string
		repoSettings adapters.RepositorySettings
	)

	env, err = lenv.Load()

	bundle = li18n.GetBundle()
	logLang = custom_log.GetLogLang(env)

	custom_log.SetConfig(env)

	if err != nil {
		log.Error().Err(err).Msg("error loading env")
		return
	} else {
		log.Info().Msg("env loaded successfully in '" + env["ENV"] + "'")
	}

	repoSettings, err = adapters.GetRepositorySettings(env)

	if err != nil {
		log.Error().Err(err).Msg("error loading repository")
		return
	} else {
		log.Info().Msg("repository loaded successfully")
	}

	db, err = repoSettings.GetConnection(env)

	if err != nil {
		log.Error().Err(err).Msg("error loading db")
		return
	} else {
		log.Info().Msg("db loaded successfully")
		defer db.Close()
	}

	log.Info().Msg("running migrations...")
	err = lmigration.Up(db, repoSettings.GetMigration)

	if err != nil && !errors.Is(err, lmigration.ErrNoChange) {
		log.Error().Err(err).Msg("error running migrations")
		return
	} else {
		log.Info().Msg("migrations completed successfully")
	}

	if startServer(
		env,
		repoSettings.GetRepositories(db),
		bundle,
		logLang,
	) != nil {
		log.Error().Err(err).Msg("error start server api")
	}
}

func startServer(
	env map[string]string,
	repositories repository.Repositories,
	bundle *i18n.Bundle,
	logLang string,
) error {
	var address string

	if envPort, exists := env["SERVER_PORT"]; exists {
		address = ":" + envPort
	} else {
		address = ":" + DEFAULT_PORT
	}

	var e *echo.Echo = echo.New()

	e.HideBanner = true

	middleware.SetMiddleware(e, repositories, bundle, logLang)
	route.SetRootRoutes(e)

	return e.Start(address)
}

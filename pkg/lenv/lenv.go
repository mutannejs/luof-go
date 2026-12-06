package lenv

import (
	"flag"

	"github.com/mutannejs/luof-go/pkg/li18n"
	"github.com/mutannejs/luof-go/pkg/lpath"

	"github.com/joho/godotenv"
	"github.com/nicksnyder/go-i18n/v2/i18n"
)

var (
	LENV_ERROR_LOAD = &i18n.Message{
		ID: "LENV_ERROR_LOAD",
		One: "error load enviroment variables",
	}
)

func Load() (env map[string]string, err *li18n.Message) {
	env, err = loadEnv()

	var environment string
	var isTest bool

	flag.StringVar(&environment, "env", "", "execution environment")
	flag.BoolVar(&isTest, "test", false, "is test environment")
	flag.Parse()

	if isTest || environment == "test" {
		env["ENV"] = "test"
	} else if environment != "" {
		env["ENV"] = environment
	}

	return
}

func LoadTest() (env map[string]string, err *li18n.Message) {
	env, err = loadEnv()

	if err == nil {
		env["ENV"] = "test"
	}

	return
}

func loadEnv() (env map[string]string, errM *li18n.Message) {
	if lpath.ROOT_PATH == "" {
		errM = li18n.NewI18nMessage(LENV_ERROR_LOAD)
	} else {
		var err error
		env, err = godotenv.Read(lpath.ROOT_PATH + "/.env")
		errM = li18n.NewErrMessage(err)
	}

	return
}

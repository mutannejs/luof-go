package lenv

import (
	"errors"
	"flag"

	"github.com/mutannejs/luof-go/pkg/lpath"

	"github.com/joho/godotenv"
)

var (
	LENV_ERROR_LOAD = errors.New("error reading .env in project root path")
)

func Load() (env map[string]string, err error) {
	var environment string
	var isTest bool

	flag.StringVar(&environment, "env", "", "execution environment")
	flag.BoolVar(&isTest, "test", false, "is test environment")
	flag.Parse()

	if isTest {
		environment = "test"
	}

	return loadEnv(environment)
}

func LoadTest() (env map[string]string, err error) {
	return loadEnv("test")
}

func loadEnv(suffix string) (env map[string]string, err error) {
	var envFile = ".env"

	if len(suffix) > 0 {
		envFile += "." + suffix
	}

	if lpath.ROOT_PATH == "" {
		err = LENV_ERROR_LOAD
	} else {
		env, err = godotenv.Read(lpath.GetAbsolutetPath(envFile))
	}

	return
}

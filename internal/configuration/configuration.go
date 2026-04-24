package configuration

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
	"go.uber.org/zap"
)

type AppConfig struct {
	Owner            string
	Port             string
	ConnectionString string
	SecretKey        string
}

func ReadConfig(logger *zap.Logger, isDebug bool) *AppConfig {
	var config AppConfig

	err := runGodot(isDebug)

	if err != nil {
		logger.Fatal("env variables loading failed ", zap.Error(err))
	}

	config.LoadFromEnv()

	logger.Info("Config read successfully", zap.Any("config", config))

	return &config
}

func (config *AppConfig) LoadFromEnv() {
	config.Owner = "mfturkcan"
	config.Port = getOrDefaultOs("PORT", ":4000", false)
	config.ConnectionString = getOrDefaultOs("GOOSE_DBSTRING", "", true)
	config.SecretKey = getOrDefaultOs("SECRET_KEY", "", false)
}

func runGodot(isDebug bool) error {
	var err error
	if isDebug {
		err = godotenv.Load("../../.env")
	} else {
		err = godotenv.Load("./.env")
	}

	if err != nil {
		return err
	}
	return nil
}

func getOrDefaultOs(paramName string, def string, isPanic bool) string {
	result, ok := os.LookupEnv(paramName)

	if !ok || result == "" {
		if isPanic {
			panic(fmt.Sprintf("variable is needed and not provided: %s", paramName))
		}

		return def
	}

	return result
}

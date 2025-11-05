package env

import (
	"fmt"
	"os"
	"strconv"
	"time"

	_ "github.com/joho/godotenv/autoload"
	"github.com/ronaldalds/testeaiqfome/pkg/database"
)

var AppName = MustEnvAsString("APP_NAME")
var AppVersion = MustEnvAsString("APP_VERSION")
var AppPort = MustEnvAsInt("APP_PORT")

var CollectorOpenTelemetry = MustEnvAsString("COLLECTOR_OPENTELEMETRY")

var DB = &database.DB{
	Host:     MustEnvAsString("DB_HOST"),
	Port:     MustEnvAsInt("DB_PORT"),
	User:     MustEnvAsString("DB_USER"),
	Password: MustEnvAsString("DB_PASSWORD"),
	Database: MustEnvAsString("DB_DATABASE"),
	TimeZone: MustEnvAsString("APP_TIMEZONE", "America/Fortaleza"),
	Schema:   MustEnvAsString("DB_SCHEMA"),
}

var ApiBaseUrl = MustEnvAsString("URL_FAKESTORE")

var Secret = MustEnvAsString("JWT_SECRET")

var JwtExpireAccess = MustEnvAsTime("JWT_EXPIRE_ACCESS")

func MustEnvAsString(key string, defaultValue ...string) string {
	value := os.Getenv(key)
	if value == "" {
		if len(defaultValue) > 0 {
			return defaultValue[0]
		}
		panic(fmt.Sprintf("variable %s is required", key))
	}
	return value
}

func MustEnvAsInt(key string, defaultValue ...int) int {
	valueStr := os.Getenv(key)
	if valueStr == "" {
		if len(defaultValue) > 0 {
			return defaultValue[0]
		}
		panic(fmt.Sprintf("variable %s is required", key))
	}
	value, err := strconv.Atoi(valueStr)
	if err != nil {
		panic(fmt.Sprintf("failed to convert %s to integer: %v", key, err))
	}
	return value
}

func MustEnvAsTime(key string, defaultValue ...int) time.Duration {
	valueStr := os.Getenv(key)
	if valueStr == "" {
		if len(defaultValue) > 0 {
			return time.Duration(defaultValue[0]) * time.Second
		}
		panic(fmt.Sprintf("variable %s is required", key))
	}
	value, err := strconv.Atoi(valueStr)
	if err != nil {
		panic(fmt.Sprintf("failed to convert %s to integer: %v", key, err))
	}
	return time.Duration(value) * time.Second
}

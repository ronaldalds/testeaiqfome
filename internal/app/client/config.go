package client

import (
	"time"

	"gorm.io/gorm"
)

type Config struct {
	*gorm.DB
	AppName         string
	AppVersion      string
	Secret          string
	JwtExpireAccess time.Duration
	ApiBaseUrl      string
}

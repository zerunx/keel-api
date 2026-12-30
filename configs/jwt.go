package configs

import (
	"time"

	"keel-api/internal/utils"
	"keel-api/pkg/auth"
)

var JWT = auth.Config{
	Secret:        utils.String("JWT_SECRET", "your-jwt-secret"),
	AccessExpire:  24 * time.Hour,
	RefreshExpire: 7 * 24 * time.Hour,
}

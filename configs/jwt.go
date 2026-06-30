package configs

import (
	"time"

	"nova-api/internal/utils"
	"nova-api/pkg/auth"
)

var JWT = auth.Config{
	Secret:        utils.String("JWT_SECRET", "your-jwt-secret"),
	AccessExpire:  24 * time.Hour,
	RefreshExpire: 7 * 24 * time.Hour,
}

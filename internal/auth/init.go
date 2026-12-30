package auth

import (
	"keel-api/configs"
	"keel-api/pkg/auth"
)

func Init() {
	JWT = auth.New(configs.JWT)
}

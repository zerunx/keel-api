package auth

import (
	"nova-api/configs"
	"nova-api/pkg/auth"
)

func Init() {
	JWT = auth.New(configs.JWT)
}

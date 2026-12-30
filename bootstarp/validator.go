package bootstrap

import "nova-api/pkg/validator"

func InitValidator() {
	if err := validator.Init(); err != nil {
		panic(err)
	}
}

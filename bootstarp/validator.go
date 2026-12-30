package bootstrap

import "keel-api/pkg/validator"

func InitValidator() {
	if err := validator.Init(); err != nil {
		panic(err)
	}
}

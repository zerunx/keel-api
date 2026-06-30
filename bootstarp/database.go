package bootstrap

import "nova-api/internal/database"

func InitDatabase() {
	database.Init()
}

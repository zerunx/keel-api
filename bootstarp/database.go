package bootstrap

import "keel-api/internal/database"

func InitDatabase() {
	database.Init()
}

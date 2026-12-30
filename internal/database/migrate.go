package database

import (
	"context"

	"keel-api/internal/ent"
	"keel-api/internal/ent/migrate"
)

func runMigrate(client *ent.Client) error {
	return client.Schema.Create(
		context.Background(),
		migrate.WithForeignKeys(false),
	)
}

package database

import (
	"context"

	"nova-api/internal/ent"
	"nova-api/internal/ent/migrate"
)

func runMigrate(client *ent.Client) error {
	return client.Schema.Create(
		context.Background(),
		migrate.WithForeignKeys(false),
	)
}

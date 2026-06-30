package database

import (
	"context"
	"log"

	"nova-api/internal/ent"
	"nova-api/internal/ent/migrate"
)

func runMigrate(client *ent.Client) {

	err := client.Schema.Create(
		context.Background(),
		migrate.WithForeignKeys(false),
	)

	if err != nil {
		log.Fatal(err)
	}
}

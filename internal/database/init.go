package database

import (
	"database/sql"
	"fmt"
	"log"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"

	_ "github.com/jackc/pgx/v5/stdlib"

	"keel-api/configs"
)

func Init() {

	cfg := configs.Database

	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%d sslmode=%s TimeZone=Asia/Shanghai",
		cfg.Host,
		cfg.User,
		cfg.Password,
		cfg.DBName,
		cfg.Port,
		cfg.SSLMode,
	)

	db, err := sql.Open("pgx", dsn)
	if err != nil {
		log.Fatal(err)
	}

	driver := entsql.OpenDB(dialect.Postgres, db)

	initPool(db)

	client := newClient(driver)

	if err := runMigrate(client); err != nil {
		db.Close()
		log.Fatal("migrate failed", err)
	}

	DB = client
}

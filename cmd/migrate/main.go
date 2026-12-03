package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"

	"github.com/faizkhan-06/weir/internal/platform/database/migrations"
	"github.com/joho/godotenv"
	"github.com/uptrace/bun"
	"github.com/uptrace/bun/dialect/pgdialect"
	"github.com/uptrace/bun/driver/pgdriver"
	"github.com/uptrace/bun/migrate"
)

func main() {
	_ = godotenv.Load()

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Fatal("DATABASE_URL is not set")
	}
	if len(os.Args) < 2 {
		log.Fatal("usage: go run ./cmd/migrate [init|up|down|status]")
	}

	sqldb := sql.OpenDB(pgdriver.NewConnector(pgdriver.WithDSN(dsn)))
	defer sqldb.Close()
	db := bun.NewDB(sqldb, pgdialect.New())

	ctx := context.Background()
	m := migrate.NewMigrator(db, migrations.Migrations)

	switch os.Args[1] {
	case "init":
		if err := m.Init(ctx); err != nil {
			log.Fatal(err)
		}
		fmt.Println("migration tables created")

	case "up":
		if err := m.Lock(ctx); err != nil {
			log.Fatal(err)
		}
		defer m.Unlock(ctx)

		group, err := m.Migrate(ctx)
		if err != nil {
			log.Fatal(err)
		}
		if group.IsZero() {
			fmt.Println("no new migrations")
			return
		}
		fmt.Printf("migrated to %s\n", group)

	case "down":
		if err := m.Lock(ctx); err != nil {
			log.Fatal(err)
		}
		defer m.Unlock(ctx)

		group, err := m.Rollback(ctx)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("rolled back %s\n", group)

	case "status":
		ms, err := m.MigrationsWithStatus(ctx)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(ms)

	default:
		log.Fatal("unknown command")
	}
}

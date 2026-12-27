package main

import (
	"context"
	"fmt"
	"os"

	"github.com/crm-boilerplate/backend/internal/config"
	"github.com/crm-boilerplate/backend/internal/infrastructure/postgres"
	"github.com/crm-boilerplate/backend/internal/infrastructure/security"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "config error: %v\n", err)
		os.Exit(1)
	}

	db, err := postgres.NewDB(cfg.DatabaseURL, cfg.AppEnv)
	if err != nil {
		fmt.Fprintf(os.Stderr, "db error: %v\n", err)
		os.Exit(1)
	}

	if err := postgres.Migrate(db); err != nil {
		fmt.Fprintf(os.Stderr, "migrate error: %v\n", err)
		os.Exit(1)
	}

	seeded, err := postgres.SeedDemoData(context.Background(), db, security.NewBcryptHasher())
	if err != nil {
		fmt.Fprintf(os.Stderr, "seed error: %v\n", err)
		os.Exit(1)
	}

	if seeded {
		fmt.Println("Demo data seeded successfully.")
		fmt.Println("Demo accounts:")
		fmt.Println("  admin@crm.local   / Admin123!   (admin)")
		fmt.Println("  manager@crm.local / Manager123! (manager)")
		fmt.Println("  viewer@crm.local  / Viewer123!  (viewer)")
	} else {
		fmt.Println("Database already contains users; seed skipped.")
	}
}

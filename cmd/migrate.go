package main

import (
	"database/sql"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/golang-migrate/migrate/v4"
	migratepg "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/saviganga/flolyt/api/v1/dto"
	"github.com/saviganga/flolyt/config"
)

const (
	ExitSuccess       = 0
	ExitMissingFlag   = 1
	ExitDBFailure     = 2
	ExitMigrationFail = 3
)

func main() {
	// --- CLI flags ---
	schema := flag.String("schema", "public", "DB schema to migrate")
	dir := flag.String("dir", "", "Directory containing migration files (required)")
	flag.Parse()

	if *dir == "" {
		fmt.Fprintln(os.Stderr, "ERROR: missing -dir flag (path to migration files)")
		os.Exit(ExitMissingFlag)
	}

	// --- validator ---
	dto.InitValidator()

	// --- configuration ---
	cfg := config.NewConfig()
	if err := cfg.LoadConfig(); err != nil {
		fmt.Println(err)
		os.Exit(ExitDBFailure)
	}
	fmt.Printf("config loaded for environment: %s\n", cfg.Environment)

	// --- DSN ---
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		cfg.DBHost, cfg.DBPort, cfg.DBUser, cfg.DBPassword, cfg.DBName,
	)

	// --- open DB connection ---
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger:      logger.Default.LogMode(logger.Info),
		PrepareStmt: true,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "ERROR: failed to connect to database: %v\n", err)
		os.Exit(ExitDBFailure)
	}

	sqlDB, err := db.DB()
	if err != nil {
		fmt.Fprintf(os.Stderr, "ERROR: failed to get sql.DB from gorm.DB: %v\n", err)
		os.Exit(ExitDBFailure)
	}
	defer func() {
		if err := sqlDB.Close(); err != nil {
			fmt.Fprintf(os.Stderr, "WARNING: failed to close database connection: %v\n", err)
		}
	}()

	// --- run migrations ---
	if err := runMigrations(sqlDB, *dir, *schema); err != nil {
		fmt.Fprintf(os.Stderr, "ERROR: migration failed: %v\n", err)
		os.Exit(ExitMigrationFail)
	}

	fmt.Println("Migration complete")
	os.Exit(ExitSuccess)
}

// runMigrations applies migrations from dir to the given schema
func runMigrations(db *sql.DB, dir string, schema string) error {
	driver, err := migratepg.WithInstance(db, &migratepg.Config{
		SchemaName: schema,
	})
	if err != nil {
		return fmt.Errorf("create migration driver: %w", err)
	}

	m, err := migrate.NewWithDatabaseInstance(
		"file://"+filepath.ToSlash(dir),
		"postgres",
		driver,
	)
	if err != nil {
		return fmt.Errorf("create migrate instance: %w", err)
	}

	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		return fmt.Errorf("apply migrations: %w", err)
	}

	return nil
}

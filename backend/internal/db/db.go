package db

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	"brexitrade/backend/internal/models"
	"brexitrade/backend/migrations"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/postgres"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
)

func ConnectAndMigrate(databaseURL string) (*sqlx.DB, error) {
	var conn *sqlx.DB
	var err error

	for attempt := 1; attempt <= 20; attempt++ {
		conn, err = sqlx.Connect("postgres", databaseURL)
		if err == nil {
			break
		}
		log.Printf("[db] waiting for PostgreSQL (attempt %d/20): %v", attempt, err)
		time.Sleep(1500 * time.Millisecond)
	}
	if err != nil {
		return nil, fmt.Errorf("connect to postgres: %w", err)
	}

	conn.SetMaxOpenConns(25)
	conn.SetMaxIdleConns(5)
	conn.SetConnMaxLifetime(5 * time.Minute)

	if err := runMigrations(conn); err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("run migrations: %w", err)
	}

	return conn, nil
}

func runMigrations(conn *sqlx.DB) error {
	srcDriver, err := iofs.New(migrations.FS, ".")
	if err != nil {
		return fmt.Errorf("iofs driver: %w", err)
	}

	dbDriver, err := postgres.WithInstance(conn.DB, &postgres.Config{})
	if err != nil {
		return fmt.Errorf("postgres migration driver: %w", err)
	}

	m, err := migrate.NewWithInstance("iofs", srcDriver, "postgres", dbDriver)
	if err != nil {
		return fmt.Errorf("migrate instance: %w", err)
	}

	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return fmt.Errorf("migrate up: %w", err)
	}

	log.Println("[db] database migrations applied successfully")
	return nil
}

// ResetDemoData restores factory demo data with fresh relative order timestamps.
func ResetDemoData(ctx context.Context, conn *sqlx.DB) error {
	downSQL, err := migrations.FS.ReadFile("000002_seed_demo_data.down.sql")
	if err != nil {
		return err
	}
	upSQL, err := migrations.FS.ReadFile("000002_seed_demo_data.up.sql")
	if err != nil {
		return err
	}

	tx, err := conn.BeginTxx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx, string(downSQL)); err != nil {
		return fmt.Errorf("clear existing data: %w", err)
	}
	if _, err := tx.ExecContext(ctx, string(upSQL)); err != nil {
		return fmt.Errorf("re-seed demo data: %w", err)
	}

	return tx.Commit()
}

func ResetDefaultSiteDesign(ctx context.Context, conn *sqlx.DB) (models.SiteDesign, error) {
	def := models.DefaultSiteDesign()
	_, err := conn.ExecContext(ctx, `
		INSERT INTO site_design (
			id, hero_badge, hero_title, hero_subtitle, company_about, catalog_title,
			contact_phone, contact_email, contact_address, font_family, base_font_size,
			hero_title_scale, hero_bg_image, hero_overlay_opacity, accent_theme, store_bg_theme, updated_at
		) VALUES (
			1, $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, NOW()
		)
		ON CONFLICT (id) DO UPDATE SET
			hero_badge = EXCLUDED.hero_badge,
			hero_title = EXCLUDED.hero_title,
			hero_subtitle = EXCLUDED.hero_subtitle,
			company_about = EXCLUDED.company_about,
			catalog_title = EXCLUDED.catalog_title,
			contact_phone = EXCLUDED.contact_phone,
			contact_email = EXCLUDED.contact_email,
			contact_address = EXCLUDED.contact_address,
			font_family = EXCLUDED.font_family,
			base_font_size = EXCLUDED.base_font_size,
			hero_title_scale = EXCLUDED.hero_title_scale,
			hero_bg_image = EXCLUDED.hero_bg_image,
			hero_overlay_opacity = EXCLUDED.hero_overlay_opacity,
			accent_theme = EXCLUDED.accent_theme,
			store_bg_theme = EXCLUDED.store_bg_theme,
			updated_at = NOW()
	`,
		def.HeroBadge, def.HeroTitle, def.HeroSubtitle, def.CompanyAbout, def.CatalogTitle,
		def.ContactPhone, def.ContactEmail, def.ContactAddress, def.FontFamily, def.BaseFontSize,
		def.HeroTitleScale, def.HeroBgImage, def.HeroOverlayOpacity, def.AccentTheme, def.StoreBgTheme,
	)
	return def, err
}

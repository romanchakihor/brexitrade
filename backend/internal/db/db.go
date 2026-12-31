package db

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"brexitrade/backend/internal/auth"
	"brexitrade/backend/internal/config"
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

	err = m.Up()
	var dirtyErr migrate.ErrDirty
	if errors.As(err, &dirtyErr) {
		prev := dirtyErr.Version - 1
		log.Printf("[db] warning: dirty migration version %d detected; forcing version %d and retrying...", dirtyErr.Version, prev)
		if fErr := m.Force(prev); fErr == nil {
			err = m.Up()
		}
	}
	if err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return fmt.Errorf("migrate up: %w", err)
	}

	log.Println("[db] database migrations applied successfully")
	return nil
}

// EnsureInitialAdminUser creates the initial bcrypt-protected Super Admin if admin_users is empty.
func EnsureInitialAdminUser(ctx context.Context, conn *sqlx.DB, cfg config.Config) error {
	var count int
	if err := conn.GetContext(ctx, &count, `SELECT COUNT(*) FROM admin_users`); err != nil {
		return fmt.Errorf("count admin_users: %w", err)
	}
	if count > 0 {
		return nil
	}

	username := strings.TrimSpace(cfg.AdminInitialUsername)
	if username == "" {
		username = "admin"
	}

	password := strings.TrimSpace(cfg.AdminInitialPassword)
	generated := false
	if password == "" {
		var rnd [12]byte
		_, _ = rand.Read(rnd[:])
		password = base64.RawURLEncoding.EncodeToString(rnd[:])
		generated = true
	}

	hash, err := auth.HashPassword(password)
	if err != nil {
		return fmt.Errorf("hash initial password: %w", err)
	}

	_, err = conn.ExecContext(ctx, `
		INSERT INTO admin_users (
			id, username, display_name, role_label, password_hash, permissions, is_active, created_at, updated_at
		) VALUES (
			'usr-owner', $1, 'Головний адміністратор', 'Головний адміністратор', $2, $3, TRUE, NOW(), NOW()
		)
	`, username, hash, models.AllPermissions())
	if err != nil {
		return fmt.Errorf("insert initial admin user: %w", err)
	}

	if generated {
		log.Printf("[security] Created initial Super Admin '%s' with generated password: %s (change it in Admin Cabinet or configure ADMIN_INITIAL_PASSWORD in .env)", username, password)
	} else {
		log.Printf("[security] Created initial Super Admin '%s' from ADMIN_INITIAL_PASSWORD in .env", username)
	}
	return nil
}

func ResetDefaultSiteDesign(ctx context.Context, conn *sqlx.DB) (models.SiteDesign, error) {
	def := models.DefaultSiteDesign()
	models.NormalizeSiteDesign(&def)
	_, err := conn.ExecContext(ctx, `
		INSERT INTO site_design (
			id, hero_badge, hero_title, hero_subtitle, company_about, catalog_title,
			contact_phone, contact_phones, contact_email, contact_address,
			foster_enabled, foster_nav_label, foster_badge, foster_title, foster_subtitle, foster_button_text, foster_features,
			font_family, base_font_size, hero_title_scale, hero_bg_image, hero_overlay_opacity, accent_theme, store_bg_theme, updated_at
		) VALUES (
			1, $1, $2, $3, $4, $5,
			$6, $7, $8, $9,
			$10, $11, $12, $13, $14, $15, $16,
			$17, $18, $19, $20, $21, $22, $23, NOW()
		)
		ON CONFLICT (id) DO UPDATE SET
			hero_badge = EXCLUDED.hero_badge,
			hero_title = EXCLUDED.hero_title,
			hero_subtitle = EXCLUDED.hero_subtitle,
			company_about = EXCLUDED.company_about,
			catalog_title = EXCLUDED.catalog_title,
			contact_phone = EXCLUDED.contact_phone,
			contact_phones = EXCLUDED.contact_phones,
			contact_email = EXCLUDED.contact_email,
			contact_address = EXCLUDED.contact_address,
			foster_enabled = EXCLUDED.foster_enabled,
			foster_nav_label = EXCLUDED.foster_nav_label,
			foster_badge = EXCLUDED.foster_badge,
			foster_title = EXCLUDED.foster_title,
			foster_subtitle = EXCLUDED.foster_subtitle,
			foster_button_text = EXCLUDED.foster_button_text,
			foster_features = EXCLUDED.foster_features,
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
		def.ContactPhone, def.ContactPhones, def.ContactEmail, def.ContactAddress,
		def.FosterEnabled, def.FosterNavLabel, def.FosterBadge, def.FosterTitle, def.FosterSubtitle, def.FosterButtonText, def.FosterFeatures,
		def.FontFamily, def.BaseFontSize, def.HeroTitleScale, def.HeroBgImage, def.HeroOverlayOpacity, def.AccentTheme, def.StoreBgTheme,
	)
	return def, err
}

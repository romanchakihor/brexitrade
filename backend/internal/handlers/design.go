package handlers

import (
	"net/http"
	"strings"

	"brexitrade/backend/internal/db"
	"brexitrade/backend/internal/models"
)

func (s *Server) HandleAdminGetDesign(w http.ResponseWriter, r *http.Request) {
	d, err := s.getSiteDesign(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Не вдалося завантажити дизайн")
		return
	}
	writeJSON(w, http.StatusOK, d)
}

func (s *Server) HandleAdminUpdateDesign(w http.ResponseWriter, r *http.Request) {
	var d models.SiteDesign
	if err := decodeJSON(r, &d); err != nil {
		writeError(w, http.StatusBadRequest, "Некоректні налаштування дизайну")
		return
	}

	def := models.DefaultSiteDesign()
	if strings.TrimSpace(d.HeroTitle) == "" {
		d.HeroTitle = def.HeroTitle
	}
	if strings.TrimSpace(d.FontFamily) == "" {
		d.FontFamily = def.FontFamily
	}
	if strings.TrimSpace(d.BaseFontSize) == "" {
		d.BaseFontSize = def.BaseFontSize
	}
	if strings.TrimSpace(d.HeroTitleScale) == "" {
		d.HeroTitleScale = def.HeroTitleScale
	}
	if strings.TrimSpace(d.AccentTheme) == "" {
		d.AccentTheme = def.AccentTheme
	}
	if strings.TrimSpace(d.StoreBgTheme) == "" {
		d.StoreBgTheme = def.StoreBgTheme
	}
	if d.HeroOverlayOpacity < 0.1 || d.HeroOverlayOpacity > 1.0 {
		d.HeroOverlayOpacity = 0.84
	}

	_, err := s.DB.ExecContext(r.Context(), `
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
		d.HeroBadge, d.HeroTitle, d.HeroSubtitle, d.CompanyAbout, d.CatalogTitle,
		d.ContactPhone, d.ContactEmail, d.ContactAddress, d.FontFamily, d.BaseFontSize,
		d.HeroTitleScale, d.HeroBgImage, d.HeroOverlayOpacity, d.AccentTheme, d.StoreBgTheme,
	)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Не вдалося зберегти налаштування дизайну")
		return
	}

	writeJSON(w, http.StatusOK, d)
}

func (s *Server) HandleAdminResetDesign(w http.ResponseWriter, r *http.Request) {
	def, err := db.ResetDefaultSiteDesign(r.Context(), s.DB)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Не вдалося відновити стандартний дизайн")
		return
	}
	writeJSON(w, http.StatusOK, def)
}

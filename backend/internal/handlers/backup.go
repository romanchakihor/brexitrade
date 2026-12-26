package handlers

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"brexitrade/backend/internal/models"
)

const BackupFormatIdentifier = "brexitrade-db-backup"

type BackupCounts struct {
	Categories int `json:"categories"`
	Products   int `json:"products"`
	Orders     int `json:"orders"`
	Customers  int `json:"customers"`
}

type BackupOrderRecord struct {
	ID              string             `json:"id"`
	CreatedAt       time.Time          `json:"createdAt"`
	Status          string             `json:"status"`
	CustomerName    string             `json:"customerName"`
	CustomerPhone   string             `json:"customerPhone"`
	DeliveryMethod  string             `json:"deliveryMethod"`
	DeliveryDetails string             `json:"deliveryDetails"`
	PaymentMethod   string             `json:"paymentMethod"`
	Comment         string             `json:"comment"`
	TTNAndNote      string             `json:"ttnAndNote"`
	TotalAmount     int                `json:"totalAmount"`
	TotalCost       int                `json:"totalCost"`
	TotalProfit     int                `json:"totalProfit"`
	Items           []models.OrderItem `json:"items"`
}

type BackupData struct {
	SiteDesign models.SiteDesign   `json:"siteDesign"`
	Categories []models.Category   `json:"categories"`
	Products   []models.Product    `json:"products"`
	Customers  []models.Customer   `json:"customers"`
	Orders     []BackupOrderRecord `json:"orders"`
}

type DatabaseBackupPayload struct {
	Format    string       `json:"format"`
	Version   int          `json:"version"`
	CreatedAt time.Time    `json:"createdAt"`
	Counts    BackupCounts `json:"counts"`
	Data      BackupData   `json:"data"`
}

func validateBackupPayload(payload *DatabaseBackupPayload) error {
	if payload == nil {
		return errors.New("порожній файл резервної копії")
	}
	if payload.Format != BackupFormatIdentifier {
		return errors.New("невірний формат файлу: очікується резервна копія BREXITRADE (.json)")
	}
	if len(payload.Data.Categories) == 0 {
		return errors.New("резервна копія повинна містити хоча б одну категорію товарів")
	}

	catIDs := make(map[string]bool, len(payload.Data.Categories))
	catNames := make(map[string]bool, len(payload.Data.Categories))
	for i := range payload.Data.Categories {
		c := &payload.Data.Categories[i]
		c.ID = strings.TrimSpace(c.ID)
		c.Name = strings.TrimSpace(c.Name)
		if c.ID == "" {
			c.ID = genID("cat")
		}
		if c.Name == "" {
			return errors.New("у резервній копії виявлено категорію без назви")
		}
		lowerName := strings.ToLower(c.Name)
		if catNames[lowerName] {
			return fmt.Errorf("дублікат назви категорії у резервній копії: %s", c.Name)
		}
		catNames[lowerName] = true
		catIDs[c.ID] = true
		if c.Subcategories == nil {
			c.Subcategories = models.StringSlice{}
		}
		if strings.TrimSpace(c.Icon) == "" {
			c.Icon = "folder"
		}
	}

	fallbackCatID := payload.Data.Categories[0].ID
	seenSKUs := make(map[string]bool, len(payload.Data.Products))
	for i := range payload.Data.Products {
		p := &payload.Data.Products[i]
		if strings.TrimSpace(p.ID) == "" {
			p.ID = genID("prod")
		}
		sanitizeProductInput(p)
		if p.SKU == "" || p.Name == "" {
			return errors.New("у резервній копії виявлено товар без SKU або назви")
		}
		lowerSKU := strings.ToLower(p.SKU)
		if seenSKUs[lowerSKU] {
			return fmt.Errorf("дублікат артикулу SKU у резервній копії: %s", p.SKU)
		}
		seenSKUs[lowerSKU] = true
		if !catIDs[p.CategoryID] {
			p.CategoryID = fallbackCatID
		}
	}

	return nil
}

func (s *Server) HandleAdminExportBackup(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	tx, err := s.DB.BeginTxx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Не вдалося розпочати транзакцію резервного копіювання")
		return
	}
	defer func() { _ = tx.Rollback() }()

	var design models.SiteDesign
	if err := tx.GetContext(ctx, &design, `SELECT * FROM site_design WHERE id = 1`); err != nil {
		design = models.DefaultSiteDesign()
	}

	cats := make([]models.Category, 0)
	if err := tx.SelectContext(ctx, &cats, `SELECT * FROM categories ORDER BY sort_order ASC, created_at ASC`); err != nil {
		writeError(w, http.StatusInternalServerError, "Помилка читання категорій для бекапу")
		return
	}
	for i := range cats {
		if cats[i].Subcategories == nil {
			cats[i].Subcategories = models.StringSlice{}
		}
	}

	prods := make([]models.Product, 0)
	if err := tx.SelectContext(ctx, &prods, `SELECT * FROM products ORDER BY sort_order ASC, created_at DESC`); err != nil {
		writeError(w, http.StatusInternalServerError, "Помилка читання товарів для бекапу")
		return
	}
	for i := range prods {
		if prods[i].Images == nil {
			prods[i].Images = models.StringSlice{}
		}
		if prods[i].TestingPassport == nil {
			prods[i].TestingPassport = models.StringSlice{}
		}
		if prods[i].Upgrades == nil {
			prods[i].Upgrades = models.UpgradeSlice{}
		}
	}

	customers := make([]models.Customer, 0)
	if err := tx.SelectContext(ctx, &customers, `SELECT * FROM customers ORDER BY created_at DESC`); err != nil {
		writeError(w, http.StatusInternalServerError, "Помилка читання клієнтів CRM для бекапу")
		return
	}

	rawOrders := make([]models.Order, 0)
	if err := tx.SelectContext(ctx, &rawOrders, `SELECT * FROM orders ORDER BY created_at DESC`); err != nil {
		writeError(w, http.StatusInternalServerError, "Помилка читання замовлень для бекапу")
		return
	}

	allItems := make([]models.OrderItem, 0)
	if err := tx.SelectContext(ctx, &allItems, `SELECT * FROM order_items ORDER BY id ASC`); err != nil {
		writeError(w, http.StatusInternalServerError, "Помилка читання позицій замовлень для бекапу")
		return
	}

	itemsByOrder := make(map[string][]models.OrderItem, len(rawOrders))
	for _, it := range allItems {
		if it.SelectedUpgrades == nil {
			it.SelectedUpgrades = models.SelectedUpgradeSlice{}
		}
		it.ID = 0
		itemsByOrder[it.OrderID] = append(itemsByOrder[it.OrderID], it)
	}

	backupOrders := make([]BackupOrderRecord, 0, len(rawOrders))
	for _, ord := range rawOrders {
		its := itemsByOrder[ord.ID]
		if its == nil {
			its = []models.OrderItem{}
		}
		backupOrders = append(backupOrders, BackupOrderRecord{
			ID:              ord.ID,
			CreatedAt:       ord.CreatedAt,
			Status:          ord.Status,
			CustomerName:    ord.CustomerName,
			CustomerPhone:   ord.CustomerPhone,
			DeliveryMethod:  ord.DeliveryMethod,
			DeliveryDetails: ord.DeliveryDetails,
			PaymentMethod:   ord.PaymentMethod,
			Comment:         ord.Comment,
			TTNAndNote:      ord.TTNAndNote,
			TotalAmount:     ord.TotalAmount,
			TotalCost:       ord.TotalCost,
			TotalProfit:     ord.TotalProfit,
			Items:           its,
		})
	}

	_ = tx.Commit()

	now := time.Now().UTC()
	payload := DatabaseBackupPayload{
		Format:    BackupFormatIdentifier,
		Version:   1,
		CreatedAt: now,
		Counts: BackupCounts{
			Categories: len(cats),
			Products:   len(prods),
			Orders:     len(backupOrders),
			Customers:  len(customers),
		},
		Data: BackupData{
			SiteDesign: design,
			Categories: cats,
			Products:   prods,
			Customers:  customers,
			Orders:     backupOrders,
		},
	}

	fileName := fmt.Sprintf("BREXITRADE_DB_Backup_%s.json", now.Local().Format("2006-01-02_15-04"))
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, fileName))
	w.WriteHeader(http.StatusOK)
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	_ = enc.Encode(payload)
}

func (s *Server) HandleAdminRestoreBackup(w http.ResponseWriter, r *http.Request) {
	dec := json.NewDecoder(http.MaxBytesReader(nil, r.Body, 50<<20))
	var payload DatabaseBackupPayload
	if err := dec.Decode(&payload); err != nil {
		writeError(w, http.StatusBadRequest, "Не вдалося прочитати JSON-файл резервної копії: "+err.Error())
		return
	}

	if err := validateBackupPayload(&payload); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	ctx := r.Context()
	tx, err := s.DB.BeginTxx(ctx, nil)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Помилка транзакції відновлення бази")
		return
	}
	defer func() { _ = tx.Rollback() }()

	// Clear tables in foreign-key dependency order inside the atomic transaction.
	clearStatements := []string{
		`DELETE FROM order_items`,
		`DELETE FROM orders`,
		`DELETE FROM customers`,
		`DELETE FROM products`,
		`DELETE FROM categories`,
		`DELETE FROM site_design`,
	}
	for _, stmt := range clearStatements {
		if _, err := tx.ExecContext(ctx, stmt); err != nil {
			writeError(w, http.StatusInternalServerError, "Помилка очищення таблиць перед відновленням: "+err.Error())
			return
		}
	}

	// 1. Restore site_design
	d := payload.Data.SiteDesign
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

	_, err = tx.ExecContext(ctx, `
		INSERT INTO site_design (
			id, hero_badge, hero_title, hero_subtitle, company_about, catalog_title,
			contact_phone, contact_email, contact_address, font_family, base_font_size,
			hero_title_scale, hero_bg_image, hero_overlay_opacity, accent_theme, store_bg_theme, updated_at
		) VALUES (
			1, $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, NOW()
		)
	`,
		d.HeroBadge, d.HeroTitle, d.HeroSubtitle, d.CompanyAbout, d.CatalogTitle,
		d.ContactPhone, d.ContactEmail, d.ContactAddress, d.FontFamily, d.BaseFontSize,
		d.HeroTitleScale, d.HeroBgImage, d.HeroOverlayOpacity, d.AccentTheme, d.StoreBgTheme,
	)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Помилка відновлення дизайну вітрини: "+err.Error())
		return
	}

	// 2. Restore categories
	for idx, c := range payload.Data.Categories {
		sortOrd := c.SortOrder
		if sortOrd == 0 {
			sortOrd = idx + 1
		}
		createdAt := c.CreatedAt
		if createdAt.IsZero() {
			createdAt = time.Now().UTC()
		}
		_, err := tx.ExecContext(ctx, `
			INSERT INTO categories (id, name, icon, subcategories, sort_order, created_at)
			VALUES ($1, $2, $3, $4, $5, $6)
		`, c.ID, c.Name, c.Icon, c.Subcategories, sortOrd, createdAt)
		if err != nil {
			writeError(w, http.StatusInternalServerError, fmt.Sprintf("Помилка відновлення категорії %s: %v", c.Name, err))
			return
		}
	}

	// 3. Restore products
	for idx, p := range payload.Data.Products {
		createdAt := p.CreatedAt
		if createdAt.IsZero() {
			createdAt = time.Now().UTC()
		}
		updatedAt := p.UpdatedAt
		if updatedAt.IsZero() {
			updatedAt = createdAt
		}
		sortOrd := p.SortOrder
		if sortOrd == 0 && idx > 0 {
			sortOrd = idx + 1
		}
		_, err := tx.ExecContext(ctx, `
			INSERT INTO products (
				id, sku, barcode, qr_code, name, category_id, subcategory, condition,
				price, discount_percent, wholesale_price,
				purchase_price, shipping_cost, repair_cost, expense_note,
				stock, short_specs, description, images, testing_passport, upgrades, sort_order,
				created_at, updated_at
			) VALUES (
				$1, $2, $3, $4, $5, $6, $7, $8,
				$9, $10, $11,
				$12, $13, $14, $15,
				$16, $17, $18, $19, $20, $21, $22,
				$23, $24
			)
		`,
			p.ID, p.SKU, p.Barcode, p.QRCode, p.Name, p.CategoryID, p.Subcategory, p.Condition,
			p.Price, p.DiscountPercent, p.WholesalePrice,
			p.PurchasePrice, p.ShippingCost, p.RepairCost, p.ExpenseNote,
			p.Stock, p.ShortSpecs, p.Description, p.Images, p.TestingPassport, p.Upgrades, sortOrd,
			createdAt, updatedAt,
		)
		if err != nil {
			writeError(w, http.StatusInternalServerError, fmt.Sprintf("Помилка відновлення товару %s: %v", p.SKU, err))
			return
		}
	}

	// 4. Restore CRM customers
	seenCustIDs := make(map[string]bool, len(payload.Data.Customers))
	for _, cust := range payload.Data.Customers {
		custID := strings.TrimSpace(cust.ID)
		if custID == "" || seenCustIDs[custID] {
			custID = genID("cust")
		}
		seenCustIDs[custID] = true
		createdAt := cust.CreatedAt
		if createdAt.IsZero() {
			createdAt = time.Now().UTC()
		}
		updatedAt := cust.UpdatedAt
		if updatedAt.IsZero() {
			updatedAt = createdAt
		}
		_, err := tx.ExecContext(ctx, `
			INSERT INTO customers (id, full_name, phone, preferred_delivery, preferred_payment, notes, created_at, updated_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		`, custID, strings.TrimSpace(cust.FullName), strings.TrimSpace(cust.Phone), cust.PreferredDelivery, cust.PreferredPayment, cust.Notes, createdAt, updatedAt)
		if err != nil {
			writeError(w, http.StatusInternalServerError, fmt.Sprintf("Помилка відновлення клієнта %s: %v", cust.FullName, err))
			return
		}
	}

	// 5. Restore orders and order_items
	seenOrderIDs := make(map[string]bool, len(payload.Data.Orders))
	for _, ord := range payload.Data.Orders {
		ordID := strings.TrimSpace(ord.ID)
		if ordID == "" || seenOrderIDs[ordID] {
			ordID = genID("ORD")
		}
		seenOrderIDs[ordID] = true
		createdAt := ord.CreatedAt
		if createdAt.IsZero() {
			createdAt = time.Now().UTC()
		}
		status := strings.TrimSpace(ord.Status)
		if status == "" {
			status = "Нове"
		}

		_, err := tx.ExecContext(ctx, `
			INSERT INTO orders (
				id, created_at, status, customer_name, customer_phone,
				delivery_method, delivery_details, payment_method, comment, ttn_and_note,
				total_amount, total_cost, total_profit
			) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
		`,
			ordID, createdAt, status, ord.CustomerName, ord.CustomerPhone,
			ord.DeliveryMethod, ord.DeliveryDetails, ord.PaymentMethod, ord.Comment, ord.TTNAndNote,
			ord.TotalAmount, ord.TotalCost, ord.TotalProfit,
		)
		if err != nil {
			writeError(w, http.StatusInternalServerError, fmt.Sprintf("Помилка відновлення замовлення %s: %v", ordID, err))
			return
		}

		for _, it := range ord.Items {
			selUpgrades := it.SelectedUpgrades
			if selUpgrades == nil {
				selUpgrades = models.SelectedUpgradeSlice{}
			}
			_, err := tx.ExecContext(ctx, `
				INSERT INTO order_items (
					order_id, product_id, sku, name, qty, tier_label,
					unit_price_with_upgrades, unit_purchase_price, unit_shipping_cost,
					unit_repair_cost, unit_upgrades_cost, unit_cost, selected_upgrades
				) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
			`,
				ordID, it.ProductID, it.SKU, it.Name, it.Qty, it.TierLabel,
				it.UnitPriceWithUpgrades, it.UnitPurchasePrice, it.UnitShippingCost,
				it.UnitRepairCost, it.UnitUpgradesCost, it.UnitCost, selUpgrades,
			)
			if err != nil {
				writeError(w, http.StatusInternalServerError, fmt.Sprintf("Помилка відновлення позицій замовлення %s: %v", ordID, err))
				return
			}
		}
	}

	if err := tx.Commit(); err != nil {
		writeError(w, http.StatusInternalServerError, "Не вдалося зафіксувати відновлену базу даних")
		return
	}

	bootstrap, err := s.buildAdminBootstrapPayload(ctx, currentUser(r))
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Базу відновлено, але виникла помилка читання оновлених даних")
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"restored": true,
		"counts": BackupCounts{
			Categories: len(payload.Data.Categories),
			Products:   len(payload.Data.Products),
			Orders:     len(payload.Data.Orders),
			Customers:  len(payload.Data.Customers),
		},
		"bootstrap": bootstrap,
	})
}

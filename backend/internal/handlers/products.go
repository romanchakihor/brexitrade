package handlers

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"brexitrade/backend/internal/models"

	"github.com/jmoiron/sqlx"
)

func (s *Server) HandleAdminListProducts(w http.ResponseWriter, r *http.Request) {
	prods, err := s.listProducts(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Не вдалося завантажити товари")
		return
	}
	me := currentUser(r)
	if me == nil || !me.HasPermission(models.PermCostsView) {
		for i := range prods {
			prods[i] = prods[i].WithoutCosts()
		}
	}
	writeJSON(w, http.StatusOK, prods)
}

func sanitizeProductInput(p *models.Product) {
	p.SKU = strings.TrimSpace(p.SKU)
	p.Barcode = strings.TrimSpace(p.Barcode)
	p.QRCode = strings.TrimSpace(p.QRCode)
	p.Name = strings.TrimSpace(p.Name)
	p.CategoryID = strings.TrimSpace(p.CategoryID)
	p.Subcategory = strings.TrimSpace(p.Subcategory)
	p.Condition = strings.TrimSpace(p.Condition)
	if p.Condition != "Новий" {
		p.Condition = "Вживаний"
	}
	if p.Stock < 0 {
		p.Stock = 0
	}
	if p.Price < 0 {
		p.Price = 0
	}
	if p.DiscountPercent < 0 {
		p.DiscountPercent = 0
	}
	if p.DiscountPercent > 90 {
		p.DiscountPercent = 90
	}
	if p.WholesalePrice <= 0 {
		retailDisc := models.JSRound(float64(p.Price) * (1.0 - float64(p.DiscountPercent)/100.0))
		p.WholesalePrice = models.JSRound(float64(retailDisc) * 0.9)
	}
	if p.PurchasePrice < 0 {
		p.PurchasePrice = 0
	}
	if p.ShippingCost < 0 {
		p.ShippingCost = 0
	}
	if p.RepairCost < 0 {
		p.RepairCost = 0
	}
	p.ExpenseNote = strings.TrimSpace(p.ExpenseNote)
	p.ShortSpecs = strings.TrimSpace(p.ShortSpecs)
	p.Description = strings.TrimSpace(p.Description)

	if p.Images == nil {
		p.Images = models.StringSlice{}
	}
	if p.TestingPassport == nil {
		p.TestingPassport = models.StringSlice{}
	}
	if p.Upgrades == nil {
		p.Upgrades = models.UpgradeSlice{}
	}
	for i := range p.Upgrades {
		if strings.TrimSpace(p.Upgrades[i].ID) == "" {
			p.Upgrades[i].ID = genID("upg")
		}
		if p.Upgrades[i].Price < 0 {
			p.Upgrades[i].Price = 0
		}
	}
}

func findDuplicateSKU(ctx context.Context, ext sqlx.QueryerContext, sku string, excludeID string) (*models.Product, error) {
	var existing models.Product
	var err error
	if excludeID == "" {
		err = sqlx.GetContext(ctx, ext, &existing, `SELECT * FROM products WHERE LOWER(TRIM(sku)) = LOWER(TRIM($1)) LIMIT 1`, sku)
	} else {
		err = sqlx.GetContext(ctx, ext, &existing, `SELECT * FROM products WHERE LOWER(TRIM(sku)) = LOWER(TRIM($1)) AND id <> $2 LIMIT 1`, sku, excludeID)
	}
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &existing, nil
}

func (s *Server) HandleAdminLookupProductByCode(w http.ResponseWriter, r *http.Request) {
	code := strings.TrimSpace(r.URL.Query().Get("code"))
	if code == "" {
		writeError(w, http.StatusBadRequest, "Не вказано код для пошуку")
		return
	}

	matches := make([]models.Product, 0)
	err := s.DB.SelectContext(r.Context(), &matches, `
		SELECT * FROM products
		WHERE LOWER(TRIM(barcode)) = LOWER($1)
		   OR LOWER(TRIM(qr_code)) = LOWER($1)
		   OR LOWER(TRIM(sku)) = LOWER($1)
		ORDER BY sort_order ASC
	`, code)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Помилка пошуку за кодом")
		return
	}

	me := currentUser(r)
	canViewCosts := me != nil && me.HasPermission(models.PermCostsView)
	for i := range matches {
		if !canViewCosts {
			matches[i] = matches[i].WithoutCosts()
		}
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"code":    code,
		"matches": matches,
	})
}

type adjustStockRequest struct {
	Delta *int `json:"delta"`
	Stock *int `json:"stock"`
}

func (s *Server) HandleAdminAdjustProductStock(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req adjustStockRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "Некоректні дані залишку")
		return
	}

	var p models.Product
	var err error
	if req.Stock != nil {
		st := *req.Stock
		if st < 0 {
			st = 0
		}
		err = s.DB.GetContext(r.Context(), &p, `
			UPDATE products SET stock = $1, updated_at = NOW() WHERE id = $2 RETURNING *
		`, st, id)
	} else if req.Delta != nil {
		err = s.DB.GetContext(r.Context(), &p, `
			UPDATE products SET stock = GREATEST(0, stock + $1), updated_at = NOW() WHERE id = $2 RETURNING *
		`, *req.Delta, id)
	} else {
		writeError(w, http.StatusBadRequest, "Вкажіть нову кількість або зміну залишку")
		return
	}

	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "Товар не знайдено")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Помилка оновлення залишку на складі")
		return
	}

	me := currentUser(r)
	if me == nil || !me.HasPermission(models.PermCostsView) {
		p = p.WithoutCosts()
	}
	writeJSON(w, http.StatusOK, p)
}

func (s *Server) HandleAdminCreateProduct(w http.ResponseWriter, r *http.Request) {
	var p models.Product
	if err := decodeJSON(r, &p); err != nil {
		writeError(w, http.StatusBadRequest, "Некоректні дані товару")
		return
	}
	sanitizeProductInput(&p)
	if p.SKU == "" || p.Name == "" {
		writeError(w, http.StatusBadRequest, "Заповніть обовʼязкові поля SKU та Назву товару")
		return
	}

	me := currentUser(r)
	canViewCosts := me != nil && me.HasPermission(models.PermCostsView)
	if !canViewCosts {
		p.PurchasePrice = 0
		p.ShippingCost = 0
		p.RepairCost = 0
		p.ExpenseNote = ""
	}

	ctx := r.Context()
	dup, err := findDuplicateSKU(ctx, s.DB, p.SKU, "")
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Помилка перевірки SKU")
		return
	}
	if dup != nil {
		dupOut := *dup
		if !canViewCosts {
			dupOut = dupOut.WithoutCosts()
		}
		writeJSON(w, http.StatusConflict, map[string]any{
			"error":            fmt.Sprintf("Артикул SKU \"%s\" вже зайнятий товаром \"%s\"! Змініть артикул.", p.SKU, dup.Name),
			"duplicateProduct": dupOut,
		})
		return
	}

	p.ID = genID("prod")
	var minSort int
	_ = s.DB.GetContext(ctx, &minSort, `SELECT COALESCE(MIN(sort_order), 1) - 1 FROM products`)
	p.SortOrder = minSort

	err = s.DB.GetContext(ctx, &p, `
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
			NOW(), NOW()
		) RETURNING *
	`,
		p.ID, p.SKU, p.Barcode, p.QRCode, p.Name, p.CategoryID, p.Subcategory, p.Condition,
		p.Price, p.DiscountPercent, p.WholesalePrice,
		p.PurchasePrice, p.ShippingCost, p.RepairCost, p.ExpenseNote,
		p.Stock, p.ShortSpecs, p.Description, p.Images, p.TestingPassport, p.Upgrades, p.SortOrder,
	)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Не вдалося зберегти новий товар: "+err.Error())
		return
	}

	if !canViewCosts {
		p = p.WithoutCosts()
	}
	writeJSON(w, http.StatusCreated, p)
}

func (s *Server) HandleAdminUpdateProduct(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		writeError(w, http.StatusBadRequest, "Не вказано ID товару")
		return
	}

	var p models.Product
	if err := decodeJSON(r, &p); err != nil {
		writeError(w, http.StatusBadRequest, "Некоректні дані товару")
		return
	}
	p.ID = id
	sanitizeProductInput(&p)
	if p.SKU == "" || p.Name == "" {
		writeError(w, http.StatusBadRequest, "Заповніть обовʼязкові поля SKU та Назву товару")
		return
	}

	me := currentUser(r)
	canViewCosts := me != nil && me.HasPermission(models.PermCostsView)

	ctx := r.Context()
	dup, err := findDuplicateSKU(ctx, s.DB, p.SKU, id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Помилка перевірки SKU")
		return
	}
	if dup != nil {
		dupOut := *dup
		if !canViewCosts {
			dupOut = dupOut.WithoutCosts()
		}
		writeJSON(w, http.StatusConflict, map[string]any{
			"error":            fmt.Sprintf("Артикул SKU \"%s\" вже зайнятий товаром \"%s\"! Змініть артикул.", p.SKU, dup.Name),
			"duplicateProduct": dupOut,
		})
		return
	}

	tx, err := s.DB.BeginTxx(ctx, nil)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Помилка транзакції")
		return
	}
	defer func() { _ = tx.Rollback() }()

	if !canViewCosts {
		// Preserve internal cost fields when edited by staff without costs_view permission.
		var cur models.Product
		if err := tx.GetContext(ctx, &cur, `SELECT * FROM products WHERE id = $1`, id); err == nil {
			p.PurchasePrice = cur.PurchasePrice
			p.ShippingCost = cur.ShippingCost
			p.RepairCost = cur.RepairCost
			p.ExpenseNote = cur.ExpenseNote
		}
	}

	err = tx.GetContext(ctx, &p, `
		UPDATE products SET
			sku = $1, barcode = $2, qr_code = $3, name = $4, category_id = $5, subcategory = $6, condition = $7,
			price = $8, discount_percent = $9, wholesale_price = $10,
			purchase_price = $11, shipping_cost = $12, repair_cost = $13, expense_note = $14,
			stock = $15, short_specs = $16, description = $17,
			images = $18, testing_passport = $19, upgrades = $20,
			updated_at = NOW()
		WHERE id = $21
		RETURNING *
	`,
		p.SKU, p.Barcode, p.QRCode, p.Name, p.CategoryID, p.Subcategory, p.Condition,
		p.Price, p.DiscountPercent, p.WholesalePrice,
		p.PurchasePrice, p.ShippingCost, p.RepairCost, p.ExpenseNote,
		p.Stock, p.ShortSpecs, p.Description,
		p.Images, p.TestingPassport, p.Upgrades,
		id,
	)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "Товар не знайдено")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Помилка оновлення товару: "+err.Error())
		return
	}

	if canViewCosts {
		if err := s.recalculateAllOrdersCostsTx(ctx, tx); err != nil {
			writeError(w, http.StatusInternalServerError, "Помилка перерахунку прибутку замовлень")
			return
		}
	}

	if err := tx.Commit(); err != nil {
		writeError(w, http.StatusInternalServerError, "Помилка збереження змін")
		return
	}

	if !canViewCosts {
		p = p.WithoutCosts()
	}
	writeJSON(w, http.StatusOK, p)
}

func (s *Server) HandleAdminDeleteProduct(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	res, err := s.DB.ExecContext(r.Context(), `DELETE FROM products WHERE id = $1`, id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Не вдалося видалити товар")
		return
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		writeError(w, http.StatusNotFound, "Товар не знайдено")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"deleted": true})
}

type bulkDiscountRequest struct {
	ProductIDs      []string `json:"productIds"`
	DiscountPercent int      `json:"discountPercent"`
}

func (s *Server) HandleAdminBulkDiscount(w http.ResponseWriter, r *http.Request) {
	var req bulkDiscountRequest
	if err := decodeJSON(r, &req); err != nil || len(req.ProductIDs) == 0 {
		writeError(w, http.StatusBadRequest, "Спочатку відмітьте галочками товари у таблиці!")
		return
	}
	pct := req.DiscountPercent
	if pct < 0 {
		pct = 0
	}
	if pct > 90 {
		pct = 90
	}

	query, args, err := sqlx.In(`UPDATE products SET discount_percent = ?, updated_at = NOW() WHERE id IN (?)`, pct, req.ProductIDs)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Некоректний список товарів")
		return
	}
	query = s.DB.Rebind(query)
	res, err := s.DB.ExecContext(r.Context(), query, args...)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Не вдалося застосувати знижку")
		return
	}
	count, _ := res.RowsAffected()
	writeJSON(w, http.StatusOK, map[string]any{"updatedCount": count, "discountPercent": pct})
}

type quickDiscountRequest struct {
	DiscountPercent int `json:"discountPercent"`
}

func (s *Server) HandleAdminQuickDiscount(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req quickDiscountRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "Некоректне значення знижки")
		return
	}
	pct := req.DiscountPercent
	if pct < 0 {
		pct = 0
	}
	if pct > 90 {
		pct = 90
	}

	var p models.Product
	err := s.DB.GetContext(r.Context(), &p, `
		UPDATE products SET discount_percent = $1, updated_at = NOW() WHERE id = $2 RETURNING *
	`, pct, id)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "Товар не знайдено")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Помилка збереження знижки")
		return
	}
	me := currentUser(r)
	if me == nil || !me.HasPermission(models.PermCostsView) {
		p = p.WithoutCosts()
	}
	writeJSON(w, http.StatusOK, p)
}

type quickCostsRequest struct {
	PurchasePrice int    `json:"purchasePrice"`
	ShippingCost  int    `json:"shippingCost"`
	RepairCost    int    `json:"repairCost"`
	ExpenseNote   string `json:"expenseNote"`
}

func (s *Server) HandleAdminQuickCosts(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req quickCostsRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "Некоректні дані витрат")
		return
	}
	if req.PurchasePrice < 0 {
		req.PurchasePrice = 0
	}
	if req.ShippingCost < 0 {
		req.ShippingCost = 0
	}
	if req.RepairCost < 0 {
		req.RepairCost = 0
	}

	ctx := r.Context()
	tx, err := s.DB.BeginTxx(ctx, nil)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Помилка транзакції")
		return
	}
	defer func() { _ = tx.Rollback() }()

	var p models.Product
	err = tx.GetContext(ctx, &p, `
		UPDATE products
		SET purchase_price = $1, shipping_cost = $2, repair_cost = $3, expense_note = $4, updated_at = NOW()
		WHERE id = $5
		RETURNING *
	`, req.PurchasePrice, req.ShippingCost, req.RepairCost, strings.TrimSpace(req.ExpenseNote), id)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "Товар не знайдено")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Помилка оновлення витрат")
		return
	}

	if err := s.recalculateAllOrdersCostsTx(ctx, tx); err != nil {
		writeError(w, http.StatusInternalServerError, "Помилка перерахунку прибутку в замовленнях")
		return
	}

	if err := tx.Commit(); err != nil {
		writeError(w, http.StatusInternalServerError, "Помилка збереження витрат")
		return
	}

	writeJSON(w, http.StatusOK, p)
}

type excelImportItem struct {
	SKU             string                 `json:"sku"`
	Barcode         string                 `json:"barcode"`
	QRCode          string                 `json:"qrCode"`
	Name            string                 `json:"name"`
	CategoryName    string                 `json:"categoryName"`
	Subcategory     string                 `json:"subcategory"`
	Condition       string                 `json:"condition"`
	Stock           int                    `json:"stock"`
	Price           int                    `json:"price"`
	DiscountPercent int                    `json:"discountPercent"`
	WholesalePrice  int                    `json:"wholesalePrice"`
	PurchasePrice   int                    `json:"purchasePrice"`
	ShippingCost    int                    `json:"shippingCost"`
	RepairCost      int                    `json:"repairCost"`
	ExpenseNote     string                 `json:"expenseNote"`
	ShortSpecs      string                 `json:"shortSpecs"`
	Description     string                 `json:"description"`
	TestingPassport []string               `json:"testingPassport"`
	Upgrades        []models.UpgradeOption `json:"upgrades"`
	Images          []string               `json:"images"`
}

type excelImportRequest struct {
	Mode  string            `json:"mode"` // "skip" | "overwrite"
	Items []excelImportItem `json:"items"`
}

func (s *Server) HandleAdminImportProducts(w http.ResponseWriter, r *http.Request) {
	var req excelImportRequest
	if err := decodeJSON(r, &req); err != nil || len(req.Items) == 0 {
		writeError(w, http.StatusBadRequest, "Немає позицій для імпорту")
		return
	}

	me := currentUser(r)
	canViewCosts := me != nil && me.HasPermission(models.PermCostsView)

	ctx := r.Context()
	tx, err := s.DB.BeginTxx(ctx, nil)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Помилка транзакції імпорту")
		return
	}
	defer func() { _ = tx.Rollback() }()

	cats := make([]models.Category, 0)
	if err := tx.SelectContext(ctx, &cats, `SELECT * FROM categories ORDER BY sort_order ASC`); err != nil {
		writeError(w, http.StatusInternalServerError, "Помилка читання категорій")
		return
	}

	findOrCreateCat := func(catName, subName string) (string, error) {
		cleanCat := strings.TrimSpace(catName)
		if cleanCat == "" {
			cleanCat = "Ноутбуки"
		}
		cleanSub := strings.TrimSpace(subName)

		for idx := range cats {
			if strings.EqualFold(strings.TrimSpace(cats[idx].Name), cleanCat) {
				if cleanSub != "" {
					hasSub := false
					for _, sSub := range cats[idx].Subcategories {
						if strings.EqualFold(strings.TrimSpace(sSub), cleanSub) {
							hasSub = true
							break
						}
					}
					if !hasSub {
						cats[idx].Subcategories = append(cats[idx].Subcategories, cleanSub)
						_, err := tx.ExecContext(ctx, `UPDATE categories SET subcategories = $1 WHERE id = $2`, cats[idx].Subcategories, cats[idx].ID)
						if err != nil {
							return "", err
						}
					}
				}
				return cats[idx].ID, nil
			}
		}

		newCat := models.Category{
			ID:            genID("cat"),
			Name:          cleanCat,
			Icon:          "folder",
			Subcategories: models.StringSlice{},
			SortOrder:     len(cats) + 1,
		}
		if cleanSub != "" {
			newCat.Subcategories = models.StringSlice{cleanSub}
		}
		_, err := tx.ExecContext(ctx, `
			INSERT INTO categories (id, name, icon, subcategories, sort_order, created_at)
			VALUES ($1, $2, $3, $4, $5, NOW())
		`, newCat.ID, newCat.Name, newCat.Icon, newCat.Subcategories, newCat.SortOrder)
		if err != nil {
			return "", err
		}
		cats = append(cats, newCat)
		return newCat.ID, nil
	}

	var minSort int
	_ = tx.GetContext(ctx, &minSort, `SELECT COALESCE(MIN(sort_order), 1) FROM products`)

	addedCount := 0
	updatedCount := 0

	for _, item := range req.Items {
		sku := strings.TrimSpace(item.SKU)
		name := strings.TrimSpace(item.Name)
		if sku == "" || name == "" {
			continue
		}

		catID, err := findOrCreateCat(item.CategoryName, item.Subcategory)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "Помилка створення категорії при імпорті")
			return
		}

		prod := models.Product{
			SKU:             sku,
			Barcode:         item.Barcode,
			QRCode:          item.QRCode,
			Name:            name,
			CategoryID:      catID,
			Subcategory:     strings.TrimSpace(item.Subcategory),
			Condition:       item.Condition,
			Stock:           item.Stock,
			Price:           item.Price,
			DiscountPercent: item.DiscountPercent,
			WholesalePrice:  item.WholesalePrice,
			PurchasePrice:   item.PurchasePrice,
			ShippingCost:    item.ShippingCost,
			RepairCost:      item.RepairCost,
			ExpenseNote:     item.ExpenseNote,
			ShortSpecs:      item.ShortSpecs,
			Description:     item.Description,
			Images:          models.StringSlice(item.Images),
			TestingPassport: models.StringSlice(item.TestingPassport),
			Upgrades:        models.UpgradeSlice(item.Upgrades),
		}
		if !canViewCosts {
			prod.PurchasePrice = 0
			prod.ShippingCost = 0
			prod.RepairCost = 0
			prod.ExpenseNote = ""
		}
		if len(prod.TestingPassport) == 0 {
			prod.TestingPassport = models.StringSlice{"Перевірено сервісом БРЕКЗІТ ТРЕЙД", "Гарантія 6 міс."}
		}
		sanitizeProductInput(&prod)

		existing, err := findDuplicateSKU(ctx, tx, prod.SKU, "")
		if err != nil {
			writeError(w, http.StatusInternalServerError, "Помилка перевірки дублікатів SKU")
			return
		}

		if existing != nil {
			if req.Mode == "overwrite" {
				imgs := prod.Images
				if len(imgs) == 0 {
					imgs = existing.Images
				}
				barcode := prod.Barcode
				if barcode == "" {
					barcode = existing.Barcode
				}
				qrCode := prod.QRCode
				if qrCode == "" {
					qrCode = existing.QRCode
				}
				if !canViewCosts {
					prod.PurchasePrice = existing.PurchasePrice
					prod.ShippingCost = existing.ShippingCost
					prod.RepairCost = existing.RepairCost
					prod.ExpenseNote = existing.ExpenseNote
				}
				_, err := tx.ExecContext(ctx, `
					UPDATE products SET
						sku = $1, barcode = $2, qr_code = $3, name = $4, category_id = $5, subcategory = $6, condition = $7,
						price = $8, discount_percent = $9, wholesale_price = $10,
						purchase_price = $11, shipping_cost = $12, repair_cost = $13, expense_note = $14,
						stock = $15, short_specs = $16, description = $17,
						images = $18, testing_passport = $19, upgrades = $20,
						updated_at = NOW()
					WHERE id = $21
				`,
					prod.SKU, barcode, qrCode, prod.Name, prod.CategoryID, prod.Subcategory, prod.Condition,
					prod.Price, prod.DiscountPercent, prod.WholesalePrice,
					prod.PurchasePrice, prod.ShippingCost, prod.RepairCost, prod.ExpenseNote,
					prod.Stock, prod.ShortSpecs, prod.Description,
					imgs, prod.TestingPassport, prod.Upgrades,
					existing.ID,
				)
				if err != nil {
					writeError(w, http.StatusInternalServerError, "Помилка оновлення товару при імпорті")
					return
				}
				updatedCount++
			}
			continue
		}

		minSort--
		prod.ID = genID("prod-imp")
		prod.SortOrder = minSort
		_, err = tx.ExecContext(ctx, `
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
				NOW(), NOW()
			)
		`,
			prod.ID, prod.SKU, prod.Barcode, prod.QRCode, prod.Name, prod.CategoryID, prod.Subcategory, prod.Condition,
			prod.Price, prod.DiscountPercent, prod.WholesalePrice,
			prod.PurchasePrice, prod.ShippingCost, prod.RepairCost, prod.ExpenseNote,
			prod.Stock, prod.ShortSpecs, prod.Description, prod.Images, prod.TestingPassport, prod.Upgrades, prod.SortOrder,
		)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "Помилка додавання товару при імпорті")
			return
		}
		addedCount++
	}

	if updatedCount > 0 && canViewCosts {
		if err := s.recalculateAllOrdersCostsTx(ctx, tx); err != nil {
			writeError(w, http.StatusInternalServerError, "Помилка перерахунку прибутку замовлень")
			return
		}
	}

	if err := tx.Commit(); err != nil {
		writeError(w, http.StatusInternalServerError, "Помилка фіксації імпорту")
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"addedCount":   addedCount,
		"updatedCount": updatedCount,
	})
}

package handlers

import (
	"crypto/rand"
	"database/sql"
	"errors"
	"fmt"
	"math/big"
	"net/http"
	"strings"
	"time"

	"brexitrade/backend/internal/auth"
	"brexitrade/backend/internal/models"
)

// Precomputed dummy bcrypt hash used when a username does not exist to prevent user enumeration timing leaks.
const dummyBcryptHash = "$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy"

func (s *Server) HandleHealth(w http.ResponseWriter, r *http.Request) {
	if err := s.DB.PingContext(r.Context()); err != nil {
		writeError(w, http.StatusServiceUnavailable, "database unavailable")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"status": "ok"})
}

func (s *Server) HandleGetStorefront(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	design, err := s.getSiteDesign(ctx)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "не вдалося завантажити налаштування дизайну")
		return
	}

	cats, err := s.listCategories(ctx)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "не вдалося завантажити категорії")
		return
	}

	prods, err := s.listProducts(ctx)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "не вдалося завантажити каталог товарів")
		return
	}

	pubProds := make([]models.PublicProduct, 0, len(prods))
	for _, p := range prods {
		pubProds = append(pubProds, p.ToPublic())
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"siteDesign": design,
		"categories": cats,
		"products":   pubProds,
	})
}

type loginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
	PIN      string `json:"pin"`
}

func formatDurationUA(d time.Duration) string {
	secs := int(d.Seconds())
	if secs < 1 {
		secs = 1
	}
	mins := secs / 60
	rem := secs % 60
	if mins > 0 {
		return fmt.Sprintf("%d хв. %d сек.", mins, rem)
	}
	return fmt.Sprintf("%d сек.", rem)
}

func (s *Server) HandleAdminLogin(w http.ResponseWriter, r *http.Request) {
	ip := auth.ClientIP(r)
	if blocked, remaining := s.Limiter.CheckBlocked(ip); blocked {
		writeJSON(w, http.StatusTooManyRequests, map[string]any{
			"error":            fmt.Sprintf("Забагато невдалих спроб входу! Доступ заблоковано ще на %s", formatDurationUA(remaining)),
			"retryAfterSecond": int(remaining.Seconds()),
		})
		return
	}

	var req loginRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "Некоректний запит авторизації")
		return
	}

	username := strings.TrimSpace(req.Username)
	if username == "" {
		username = "admin"
	}
	secretInput := strings.TrimSpace(req.Password)
	if secretInput == "" {
		secretInput = strings.TrimSpace(req.PIN)
	}

	var user models.AdminUser
	err := s.DB.GetContext(r.Context(), &user, `
		SELECT * FROM admin_users WHERE LOWER(TRIM(username)) = LOWER(TRIM($1)) LIMIT 1
	`, username)

	if errors.Is(err, sql.ErrNoRows) {
		// Equalize response time against real bcrypt verification
		_ = auth.CheckPassword(secretInput, dummyBcryptHash)
		left, blockedFor := s.Limiter.RecordFailure(ip)
		if blockedFor > 0 {
			writeError(w, http.StatusTooManyRequests, fmt.Sprintf("Вичерпано ліміт спроб! Вхід заблоковано на %s", formatDurationUA(blockedFor)))
			return
		}
		writeError(w, http.StatusUnauthorized, fmt.Sprintf("Невірний логін або пароль. Залишилось спроб: %d", left))
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Помилка перевірки облікового запису")
		return
	}

	if !auth.CheckPassword(secretInput, user.PasswordHash) {
		left, blockedFor := s.Limiter.RecordFailure(ip)
		if blockedFor > 0 {
			writeError(w, http.StatusTooManyRequests, fmt.Sprintf("Вичерпано ліміт спроб! Вхід заблоковано на %s", formatDurationUA(blockedFor)))
			return
		}
		writeError(w, http.StatusUnauthorized, fmt.Sprintf("Невірний логін або пароль. Залишилось спроб: %d", left))
		return
	}

	if !user.IsActive {
		writeError(w, http.StatusForbidden, "Цей обліковий запис вимкнено головним адміністратором.")
		return
	}

	s.Limiter.RecordSuccess(ip)
	_, _ = s.DB.ExecContext(r.Context(), `UPDATE admin_users SET last_login_at = NOW() WHERE id = $1`, user.ID)

	token, exp, err := auth.IssueToken(user.ID, user.Username, s.Cfg.TokenSecret, 24*time.Hour)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Не вдалося створити токен сесії")
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     auth.SessionCookieName,
		Value:    token,
		Path:     "/",
		Expires:  exp,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})

	writeJSON(w, http.StatusOK, map[string]any{
		"token":     token,
		"expiresAt": exp,
		"user":      user,
	})
}

func (s *Server) HandleAdminLogout(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{
		Name:     auth.SessionCookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
	writeJSON(w, http.StatusOK, map[string]any{"loggedOut": true})
}

func (s *Server) HandleAdminVerify(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"authenticated": true,
		"user":          currentUser(r),
	})
}

type checkoutItemInput struct {
	ProductID          string   `json:"productId"`
	Qty                int      `json:"qty"`
	SelectedUpgradeIDs []string `json:"selectedUpgradeIds"`
}

type createOrderRequest struct {
	CustomerName    string              `json:"customerName"`
	CustomerPhone   string              `json:"customerPhone"`
	DeliveryMethod  string              `json:"deliveryMethod"`
	DeliveryDetails string              `json:"deliveryDetails"`
	PaymentMethod   string              `json:"paymentMethod"`
	Comment         string              `json:"comment"`
	Items           []checkoutItemInput `json:"items"`
}

func (s *Server) HandleCreatePublicOrder(w http.ResponseWriter, r *http.Request) {
	var req createOrderRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "Некоректні дані замовлення")
		return
	}

	req.CustomerName = strings.TrimSpace(req.CustomerName)
	req.CustomerPhone = strings.TrimSpace(req.CustomerPhone)
	req.DeliveryMethod = strings.TrimSpace(req.DeliveryMethod)
	req.DeliveryDetails = strings.TrimSpace(req.DeliveryDetails)
	req.PaymentMethod = strings.TrimSpace(req.PaymentMethod)
	req.Comment = strings.TrimSpace(req.Comment)

	if req.CustomerName == "" || req.CustomerPhone == "" || req.DeliveryDetails == "" {
		writeError(w, http.StatusBadRequest, "Будь ласка, заповніть ПІБ, телефон та реквізити доставки.")
		return
	}
	if len(req.Items) == 0 {
		writeError(w, http.StatusBadRequest, "Ваш кошик порожній!")
		return
	}
	if req.DeliveryMethod == "" {
		req.DeliveryMethod = "Нова Пошта"
	}
	if req.PaymentMethod == "" {
		req.PaymentMethod = "Післяплата"
	}

	ctx := r.Context()
	tx, err := s.DB.BeginTxx(ctx, nil)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Помилка транзакції бази даних")
		return
	}
	defer func() { _ = tx.Rollback() }()

	var orderID string
	for attempt := 0; attempt < 10; attempt++ {
		nBig, _ := rand.Int(rand.Reader, big.NewInt(8900))
		candidate := fmt.Sprintf("ORD-%d-%d", time.Now().Year(), 1050+nBig.Int64())
		var exists bool
		_ = tx.GetContext(ctx, &exists, `SELECT EXISTS(SELECT 1 FROM orders WHERE id = $1)`, candidate)
		if !exists {
			orderID = candidate
			break
		}
	}
	if orderID == "" {
		orderID = fmt.Sprintf("ORD-%d-%d", time.Now().Year(), time.Now().Unix()%100000)
	}

	totalAmount := 0
	totalCost := 0
	orderItems := make([]models.OrderItem, 0, len(req.Items))
	pubItems := make([]models.PublicOrderItem, 0, len(req.Items))

	for _, inItem := range req.Items {
		if inItem.Qty <= 0 {
			continue
		}
		var prod models.Product
		err := tx.GetContext(ctx, &prod, `SELECT * FROM products WHERE id = $1 FOR UPDATE`, inItem.ProductID)
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, http.StatusBadRequest, fmt.Sprintf("Товар %s більше не доступний у каталозі", inItem.ProductID))
			return
		}
		if err != nil {
			writeError(w, http.StatusInternalServerError, "Помилка перевірки товару на складі")
			return
		}

		pricing := models.CalculateProductPricing(prod, inItem.Qty, inItem.SelectedUpgradeIDs)
		upgCost := models.JSRound(float64(pricing.UpgradesSumPerUnit) * 0.65)
		unitCost := prod.PurchasePrice + prod.ShippingCost + prod.RepairCost + upgCost

		totalAmount += pricing.LineTotal
		totalCost += unitCost * inItem.Qty

		newStock := prod.Stock - inItem.Qty
		if newStock < 0 {
			newStock = 0
		}
		if _, err := tx.ExecContext(ctx, `UPDATE products SET stock = $1, updated_at = NOW() WHERE id = $2`, newStock, prod.ID); err != nil {
			writeError(w, http.StatusInternalServerError, "Помилка оновлення залишку складу")
			return
		}

		selUpgrades := models.SelectedUpgradeSlice(pricing.ChosenUpgrades)
		if selUpgrades == nil {
			selUpgrades = models.SelectedUpgradeSlice{}
		}

		orderItems = append(orderItems, models.OrderItem{
			OrderID:               orderID,
			ProductID:             prod.ID,
			SKU:                   prod.SKU,
			Name:                  prod.Name,
			Qty:                   inItem.Qty,
			TierLabel:             pricing.TierLabel,
			UnitPriceWithUpgrades: pricing.FinalUnitWithUpgrades,
			UnitPurchasePrice:     prod.PurchasePrice,
			UnitShippingCost:      prod.ShippingCost,
			UnitRepairCost:        prod.RepairCost,
			UnitUpgradesCost:      upgCost,
			UnitCost:              unitCost,
			SelectedUpgrades:      selUpgrades,
		})

		pubItems = append(pubItems, models.PublicOrderItem{
			ProductID:             prod.ID,
			SKU:                   prod.SKU,
			Name:                  prod.Name,
			Qty:                   inItem.Qty,
			TierLabel:             pricing.TierLabel,
			UnitPriceWithUpgrades: pricing.FinalUnitWithUpgrades,
			SelectedUpgrades:      selUpgrades,
		})
	}

	if len(orderItems) == 0 {
		writeError(w, http.StatusBadRequest, "Жодної коректної позиції у замовленні")
		return
	}

	now := time.Now().UTC()
	totalProfit := totalAmount - totalCost

	_, err = tx.ExecContext(ctx, `
		INSERT INTO orders (
			id, created_at, status, customer_name, customer_phone,
			delivery_method, delivery_details, payment_method, comment, ttn_and_note,
			total_amount, total_cost, total_profit
		) VALUES ($1, $2, 'Нове', $3, $4, $5, $6, $7, $8, '', $9, $10, $11)
	`, orderID, now, req.CustomerName, req.CustomerPhone, req.DeliveryMethod, req.DeliveryDetails, req.PaymentMethod, req.Comment, totalAmount, totalCost, totalProfit)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Помилка збереження замовлення")
		return
	}

	for _, oi := range orderItems {
		_, err = tx.ExecContext(ctx, `
			INSERT INTO order_items (
				order_id, product_id, sku, name, qty, tier_label,
				unit_price_with_upgrades, unit_purchase_price, unit_shipping_cost,
				unit_repair_cost, unit_upgrades_cost, unit_cost, selected_upgrades
			) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
		`,
			oi.OrderID, oi.ProductID, oi.SKU, oi.Name, oi.Qty, oi.TierLabel,
			oi.UnitPriceWithUpgrades, oi.UnitPurchasePrice, oi.UnitShippingCost,
			oi.UnitRepairCost, oi.UnitUpgradesCost, oi.UnitCost, oi.SelectedUpgrades,
		)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "Помилка збереження позицій замовлення")
			return
		}
	}

	if err := upsertCustomerFromOrderTx(ctx, tx, req.CustomerName, req.CustomerPhone, req.DeliveryMethod, req.DeliveryDetails, req.PaymentMethod); err != nil {
		writeError(w, http.StatusInternalServerError, "Помилка синхронізації клієнта в CRM")
		return
	}

	if err := tx.Commit(); err != nil {
		writeError(w, http.StatusInternalServerError, "Не вдалося підтвердити замовлення")
		return
	}

	writeJSON(w, http.StatusCreated, models.PublicOrder{
		ID:              orderID,
		CreatedAt:       now,
		Status:          "Нове",
		CustomerName:    req.CustomerName,
		CustomerPhone:   req.CustomerPhone,
		DeliveryMethod:  req.DeliveryMethod,
		DeliveryDetails: req.DeliveryDetails,
		PaymentMethod:   req.PaymentMethod,
		Comment:         req.Comment,
		TotalAmount:     totalAmount,
		Items:           pubItems,
	})
}

package handlers

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"brexitrade/backend/internal/auth"
	"brexitrade/backend/internal/config"
	"brexitrade/backend/internal/crm"
	"brexitrade/backend/internal/models"

	"github.com/jmoiron/sqlx"
)

type ctxKey string

const ctxUserKey ctxKey = "admin_user"

type Server struct {
	DB      *sqlx.DB
	Cfg     config.Config
	Limiter *auth.LoginRateLimiter
}

func NewServer(db *sqlx.DB, cfg config.Config) *Server {
	return &Server{
		DB:      db,
		Cfg:     cfg,
		Limiter: auth.NewLoginRateLimiter(5, 15*time.Minute, 15*time.Minute),
	}
}

func currentUser(r *http.Request) *models.AdminUser {
	u, _ := r.Context().Value(ctxUserKey).(*models.AdminUser)
	return u
}

// requireAuth verifies the bearer/cookie token, checks the user is still active in PostgreSQL,
// and ensures the user holds at least one of anyOfPerms (if anyOfPerms is non-empty).
func (s *Server) requireAuth(anyOfPerms ...string) func(http.HandlerFunc) http.HandlerFunc {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			token := auth.ExtractTokenFromRequest(r)
			if token == "" {
				writeError(w, http.StatusUnauthorized, "Необхідна авторизація в кабінеті")
				return
			}
			claims, err := auth.ValidateToken(token, s.Cfg.TokenSecret)
			if err != nil {
				writeError(w, http.StatusUnauthorized, "Сесія недійсна або завершилась. Увійдіть повторно.")
				return
			}

			var user models.AdminUser
			err = s.DB.GetContext(r.Context(), &user, `SELECT * FROM admin_users WHERE id = $1`, claims.UserID)
			if errors.Is(err, sql.ErrNoRows) || err != nil {
				writeError(w, http.StatusUnauthorized, "Обліковий запис не знайдено. Увійдіть повторно.")
				return
			}
			if !user.IsActive {
				writeError(w, http.StatusForbidden, "Ваш обліковий запис вимкнено адміністратором.")
				return
			}

			if len(anyOfPerms) > 0 {
				allowed := false
				for _, p := range anyOfPerms {
					if user.HasPermission(p) {
						allowed = true
						break
					}
				}
				if !allowed {
					writeError(w, http.StatusForbidden, "У вас недостатньо прав доступу для виконання цієї дії.")
					return
				}
			}

			ctx := context.WithValue(r.Context(), ctxUserKey, &user)
			next(w, r.WithContext(ctx))
		}
	}
}

func (s *Server) requireAllPerms(allPerms ...string) func(http.HandlerFunc) http.HandlerFunc {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return s.requireAuth()(func(w http.ResponseWriter, r *http.Request) {
			u := currentUser(r)
			for _, p := range allPerms {
				if u == nil || !u.HasPermission(p) {
					writeError(w, http.StatusForbidden, "У вас недостатньо прав доступу для виконання цієї дії.")
					return
				}
			}
			next(w, r)
		})
	}
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(payload); err != nil {
		log.Printf("[http] encode json error: %v", err)
	}
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]any{"error": msg})
}

func decodeJSON(r *http.Request, dst any) error {
	dec := json.NewDecoder(http.MaxBytesReader(nil, r.Body, 50<<20))
	return dec.Decode(dst)
}

func genID(prefix string) string {
	var b [4]byte
	_, _ = rand.Read(b[:])
	return fmt.Sprintf("%s-%d-%s", prefix, time.Now().UnixMilli(), hex.EncodeToString(b[:]))
}

func (s *Server) getSiteDesign(ctx context.Context) (models.SiteDesign, error) {
	var d models.SiteDesign
	err := s.DB.GetContext(ctx, &d, `SELECT * FROM site_design WHERE id = 1`)
	if err != nil {
		def := models.DefaultSiteDesign()
		models.NormalizeSiteDesign(&def)
		return def, nil
	}
	models.NormalizeSiteDesign(&d)
	return d, nil
}

func (s *Server) listCategories(ctx context.Context) ([]models.Category, error) {
	cats := make([]models.Category, 0)
	err := s.DB.SelectContext(ctx, &cats, `SELECT * FROM categories ORDER BY sort_order ASC, created_at ASC`)
	if err != nil {
		return nil, err
	}
	for i := range cats {
		if cats[i].Subcategories == nil {
			cats[i].Subcategories = models.StringSlice{}
		}
	}
	return cats, nil
}

func (s *Server) listProducts(ctx context.Context) ([]models.Product, error) {
	prods := make([]models.Product, 0)
	err := s.DB.SelectContext(ctx, &prods, `SELECT * FROM products ORDER BY sort_order ASC, created_at DESC`)
	if err != nil {
		return nil, err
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
	return prods, nil
}

func (s *Server) listOrdersWithItems(ctx context.Context) ([]models.Order, error) {
	orders := make([]models.Order, 0)
	if err := s.DB.SelectContext(ctx, &orders, `SELECT * FROM orders ORDER BY created_at DESC`); err != nil {
		return nil, err
	}
	if len(orders) == 0 {
		return orders, nil
	}

	allItems := make([]models.OrderItem, 0)
	if err := s.DB.SelectContext(ctx, &allItems, `SELECT * FROM order_items ORDER BY id ASC`); err != nil {
		return nil, err
	}

	itemsByOrder := make(map[string][]models.OrderItem, len(orders))
	for _, it := range allItems {
		if it.SelectedUpgrades == nil {
			it.SelectedUpgrades = models.SelectedUpgradeSlice{}
		}
		itemsByOrder[it.OrderID] = append(itemsByOrder[it.OrderID], it)
	}

	for i := range orders {
		its := itemsByOrder[orders[i].ID]
		if its == nil {
			its = []models.OrderItem{}
		}
		orders[i].Items = its
	}

	for i := range orders {
		prev := make([]models.PreviousOrderMatch, 0)
		for j := range orders {
			if i == j {
				continue
			}
			m := crm.MatchBuyerIdentity(
				orders[i].CustomerPhone, orders[i].CustomerName,
				orders[j].CustomerPhone, orders[j].CustomerName,
			)
			if m.Matched {
				prev = append(prev, models.PreviousOrderMatch{
					Order: models.OrderSummary{
						ID:              orders[j].ID,
						CreatedAt:       orders[j].CreatedAt,
						Status:          orders[j].Status,
						CustomerName:    orders[j].CustomerName,
						CustomerPhone:   orders[j].CustomerPhone,
						DeliveryMethod:  orders[j].DeliveryMethod,
						DeliveryDetails: orders[j].DeliveryDetails,
						PaymentMethod:   orders[j].PaymentMethod,
						TTNAndNote:      orders[j].TTNAndNote,
						TotalAmount:     orders[j].TotalAmount,
						TotalCost:       orders[j].TotalCost,
						TotalProfit:     orders[j].TotalProfit,
						Items:           orders[j].Items,
					},
					MatchType: m.MatchType,
				})
			}
		}
		orders[i].PreviousOrders = prev
	}

	return orders, nil
}

func upsertCustomerFromOrderTx(ctx context.Context, ext sqlx.ExtContext, customerName, customerPhone, deliveryMethod, deliveryDetails, paymentMethod string) error {
	customers := make([]models.Customer, 0)
	if err := sqlx.SelectContext(ctx, ext, &customers, `SELECT * FROM customers ORDER BY created_at DESC`); err != nil {
		return err
	}

	delivSummary := deliveryMethod
	if strings.TrimSpace(deliveryDetails) != "" {
		delivSummary = fmt.Sprintf("%s (%s)", deliveryMethod, strings.TrimSpace(deliveryDetails))
	}
	if strings.TrimSpace(paymentMethod) == "" {
		paymentMethod = "Післяплата"
	}

	for _, c := range customers {
		if crm.MatchBuyerIdentity(c.Phone, c.FullName, customerPhone, customerName).Matched {
			newName := c.FullName
			if len(strings.TrimSpace(customerName)) > len(strings.TrimSpace(c.FullName)) {
				newName = strings.TrimSpace(customerName)
			}
			newPhone := c.Phone
			if strings.TrimSpace(customerPhone) != "" {
				newPhone = strings.TrimSpace(customerPhone)
			}
			_, err := ext.ExecContext(ctx, `
				UPDATE customers
				SET full_name = $1, phone = $2, preferred_delivery = $3, preferred_payment = $4, updated_at = NOW()
				WHERE id = $5
			`, newName, newPhone, delivSummary, paymentMethod, c.ID)
			return err
		}
	}

	_, err := ext.ExecContext(ctx, `
		INSERT INTO customers (id, full_name, phone, preferred_delivery, preferred_payment, notes, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, '', NOW(), NOW())
	`, genID("cust"), strings.TrimSpace(customerName), strings.TrimSpace(customerPhone), delivSummary, paymentMethod)
	return err
}

func resolveItemUnitExpenses(it models.OrderItem, prodByID map[string]models.Product, prodBySKU map[string]models.Product) (purchase, shipping, repair, upgradesCost, totalUnitCost int) {
	upgradesPriceSum := 0
	for _, u := range it.SelectedUpgrades {
		upgradesPriceSum += u.Price
	}
	if it.UnitUpgradesCost > 0 || upgradesPriceSum == 0 {
		upgradesCost = it.UnitUpgradesCost
	} else {
		upgradesCost = models.JSRound(float64(upgradesPriceSum) * 0.65)
	}

	if p, ok := prodByID[it.ProductID]; ok {
		purchase = p.PurchasePrice
		shipping = p.ShippingCost
		repair = p.RepairCost
		totalUnitCost = purchase + shipping + repair + upgradesCost
		return
	}
	if p, ok := prodBySKU[strings.ToLower(strings.TrimSpace(it.SKU))]; ok {
		purchase = p.PurchasePrice
		shipping = p.ShippingCost
		repair = p.RepairCost
		totalUnitCost = purchase + shipping + repair + upgradesCost
		return
	}

	if it.UnitPurchasePrice > 0 || it.UnitShippingCost > 0 || it.UnitRepairCost > 0 {
		purchase = it.UnitPurchasePrice
		shipping = it.UnitShippingCost
		repair = it.UnitRepairCost
		totalUnitCost = purchase + shipping + repair + upgradesCost
		return
	}

	fallbackBase := it.UnitCost - upgradesCost
	if fallbackBase < 0 {
		fallbackBase = 0
	}
	purchase = fallbackBase
	totalUnitCost = fallbackBase + upgradesCost
	return
}

func (s *Server) recalculateAllOrdersCostsTx(ctx context.Context, tx *sqlx.Tx) error {
	prods := make([]models.Product, 0)
	if err := tx.SelectContext(ctx, &prods, `SELECT * FROM products`); err != nil {
		return err
	}
	prodByID := make(map[string]models.Product, len(prods))
	prodBySKU := make(map[string]models.Product, len(prods))
	for _, p := range prods {
		prodByID[p.ID] = p
		prodBySKU[strings.ToLower(strings.TrimSpace(p.SKU))] = p
	}

	orders := make([]models.Order, 0)
	if err := tx.SelectContext(ctx, &orders, `SELECT * FROM orders`); err != nil {
		return err
	}
	items := make([]models.OrderItem, 0)
	if err := tx.SelectContext(ctx, &items, `SELECT * FROM order_items`); err != nil {
		return err
	}

	costByOrder := make(map[string]int, len(orders))
	for _, it := range items {
		p, sh, rep, upg, unitTotal := resolveItemUnitExpenses(it, prodByID, prodBySKU)
		if _, err := tx.ExecContext(ctx, `
			UPDATE order_items
			SET unit_purchase_price = $1, unit_shipping_cost = $2, unit_repair_cost = $3, unit_upgrades_cost = $4, unit_cost = $5
			WHERE id = $6
		`, p, sh, rep, upg, unitTotal, it.ID); err != nil {
			return err
		}
		costByOrder[it.OrderID] += unitTotal * it.Qty
	}

	for _, ord := range orders {
		newCost := costByOrder[ord.ID]
		newProfit := ord.TotalAmount - newCost
		if _, err := tx.ExecContext(ctx, `
			UPDATE orders SET total_cost = $1, total_profit = $2 WHERE id = $3
		`, newCost, newProfit, ord.ID); err != nil {
			return err
		}
	}
	return nil
}

package handlers

import (
	"context"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"time"

	"brexitrade/backend/internal/crm"
	"brexitrade/backend/internal/models"
)

func (s *Server) buildEnrichedCrmProfiles(ctx context.Context) ([]models.EnrichedCustomerProfile, error) {
	orders, err := s.listOrdersWithItems(ctx)
	if err != nil {
		return nil, err
	}

	customers := make([]models.Customer, 0)
	if err := s.DB.SelectContext(ctx, &customers, `SELECT * FROM customers ORDER BY created_at DESC`); err != nil {
		return nil, err
	}

	// Ensure every order has a corresponding CRM customer record.
	addedAny := false
	for _, ord := range orders {
		found := false
		for _, c := range customers {
			if crm.MatchBuyerIdentity(c.Phone, c.FullName, ord.CustomerPhone, ord.CustomerName).Matched {
				found = true
				break
			}
		}
		if !found {
			if err := upsertCustomerFromOrderTx(ctx, s.DB, ord.CustomerName, ord.CustomerPhone, ord.DeliveryMethod, ord.DeliveryDetails, ord.PaymentMethod); err == nil {
				addedAny = true
			}
		}
	}
	if addedAny {
		customers = make([]models.Customer, 0)
		if err := s.DB.SelectContext(ctx, &customers, `SELECT * FROM customers ORDER BY created_at DESC`); err != nil {
			return nil, err
		}
	}

	profiles := make([]models.EnrichedCustomerProfile, 0, len(customers))
	for _, cust := range customers {
		allHist := make([]models.CustomerOrderHistory, 0)
		ordersCount := 0
		totalLtv := 0
		totalNetProfit := 0
		var searchTokens []string

		for _, ord := range orders {
			m := crm.MatchBuyerIdentity(cust.Phone, cust.FullName, ord.CustomerPhone, ord.CustomerName)
			if !m.Matched {
				continue
			}

			allHist = append(allHist, models.CustomerOrderHistory{
				OrderSummary: models.OrderSummary{
					ID:              ord.ID,
					CreatedAt:       ord.CreatedAt,
					Status:          ord.Status,
					CustomerName:    ord.CustomerName,
					CustomerPhone:   ord.CustomerPhone,
					DeliveryMethod:  ord.DeliveryMethod,
					DeliveryDetails: ord.DeliveryDetails,
					PaymentMethod:   ord.PaymentMethod,
					TTNAndNote:      ord.TTNAndNote,
					TotalAmount:     ord.TotalAmount,
					TotalCost:       ord.TotalCost,
					TotalProfit:     ord.TotalProfit,
					Items:           ord.Items,
				},
				MatchType: m.MatchType,
			})

			if ord.Status != "Скасовано" {
				ordersCount++
				totalLtv += ord.TotalAmount
				totalNetProfit += ord.TotalProfit
			}

			for _, it := range ord.Items {
				var upgLabels []string
				for _, u := range it.SelectedUpgrades {
					upgLabels = append(upgLabels, u.Label)
				}
				searchTokens = append(searchTokens, fmt.Sprintf("%s %s %s", it.SKU, it.Name, strings.Join(upgLabels, " ")))
			}
		}

		sort.Slice(allHist, func(i, j int) bool {
			return allHist[i].CreatedAt.After(allHist[j].CreatedAt)
		})

		avgCheck := 0
		if ordersCount > 0 {
			avgCheck = models.JSRound(float64(totalLtv) / float64(ordersCount))
		}

		var lastOrderDate *time.Time
		if len(allHist) > 0 {
			t := allHist[0].CreatedAt
			lastOrderDate = &t
		}

		prefDelivery := strings.TrimSpace(cust.PreferredDelivery)
		if prefDelivery == "" {
			if len(allHist) > 0 {
				prefDelivery = fmt.Sprintf("%s (%s)", allHist[0].DeliveryMethod, allHist[0].DeliveryDetails)
			} else {
				prefDelivery = "Не вказано"
			}
		}
		prefPayment := strings.TrimSpace(cust.PreferredPayment)
		if prefPayment == "" {
			if len(allHist) > 0 {
				prefPayment = allHist[0].PaymentMethod
			} else {
				prefPayment = "Не вказано"
			}
		}

		profiles = append(profiles, models.EnrichedCustomerProfile{
			ID:                        cust.ID,
			FullName:                  cust.FullName,
			Phone:                     cust.Phone,
			PreferredDelivery:         prefDelivery,
			PreferredPayment:          prefPayment,
			Notes:                     cust.Notes,
			OrdersCount:               ordersCount,
			AllOrdersCount:            len(allHist),
			TotalLtv:                  totalLtv,
			TotalNetProfit:            totalNetProfit,
			AvgCheck:                  avgCheck,
			LastOrderDate:             lastOrderDate,
			OrdersHistory:             allHist,
			PurchasedItemsSearchIndex: strings.ToLower(strings.Join(searchTokens, " ")),
		})
	}

	return profiles, nil
}

func (s *Server) HandleAdminListCustomers(w http.ResponseWriter, r *http.Request) {
	profiles, err := s.buildEnrichedCrmProfiles(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Не вдалося завантажити базу покупців CRM")
		return
	}
	me := currentUser(r)
	if me == nil || !me.HasPermission(models.PermCostsView) {
		for i := range profiles {
			profiles[i] = profiles[i].WithoutCosts()
		}
	}
	writeJSON(w, http.StatusOK, profiles)
}

type createCustomerRequest struct {
	FullName          string `json:"fullName"`
	Phone             string `json:"phone"`
	PreferredDelivery string `json:"preferredDelivery"`
	PreferredPayment  string `json:"preferredPayment"`
	Notes             string `json:"notes"`
}

func (s *Server) HandleAdminCreateCustomer(w http.ResponseWriter, r *http.Request) {
	var req createCustomerRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "Некоректні дані покупця")
		return
	}
	fullName := strings.TrimSpace(req.FullName)
	phone := strings.TrimSpace(req.Phone)
	if fullName == "" || phone == "" {
		writeError(w, http.StatusBadRequest, "ПІБ та номер телефону є обовʼязковими")
		return
	}
	prefDeliv := strings.TrimSpace(req.PreferredDelivery)
	if prefDeliv == "" {
		prefDeliv = "Нова Пошта"
	}
	prefPay := strings.TrimSpace(req.PreferredPayment)
	if prefPay == "" {
		prefPay = "Післяплата"
	}

	ctx := r.Context()
	existing := make([]models.Customer, 0)
	if err := s.DB.SelectContext(ctx, &existing, `SELECT * FROM customers`); err != nil {
		writeError(w, http.StatusInternalServerError, "Помилка перевірки клієнтів")
		return
	}
	for _, c := range existing {
		if crm.MatchBuyerIdentity(c.Phone, c.FullName, phone, fullName).Matched {
			writeError(w, http.StatusConflict, fmt.Sprintf("Клієнт вже існує в CRM: %s (%s)", c.FullName, c.Phone))
			return
		}
	}

	newID := genID("cust")
	_, err := s.DB.ExecContext(ctx, `
		INSERT INTO customers (id, full_name, phone, preferred_delivery, preferred_payment, notes, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, NOW(), NOW())
	`, newID, fullName, phone, prefDeliv, prefPay, strings.TrimSpace(req.Notes))
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Не вдалося зберегти покупця в CRM")
		return
	}

	profiles, err := s.buildEnrichedCrmProfiles(ctx)
	if err != nil {
		writeJSON(w, http.StatusCreated, map[string]any{"id": newID})
		return
	}
	for _, p := range profiles {
		if p.ID == newID {
			writeJSON(w, http.StatusCreated, p)
			return
		}
	}
	writeJSON(w, http.StatusCreated, map[string]any{"id": newID})
}

type updateCustomerNoteRequest struct {
	Notes string `json:"notes"`
}

func (s *Server) HandleAdminUpdateCustomerNote(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req updateCustomerNoteRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "Некоректні дані")
		return
	}

	res, err := s.DB.ExecContext(r.Context(), `
		UPDATE customers SET notes = $1, updated_at = NOW() WHERE id = $2
	`, strings.TrimSpace(req.Notes), id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Не вдалося зберегти нотатку")
		return
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		writeError(w, http.StatusNotFound, "Клієнта не знайдено")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"saved": true, "notes": strings.TrimSpace(req.Notes)})
}

func (s *Server) HandleAdminDeleteCustomer(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	res, err := s.DB.ExecContext(r.Context(), `DELETE FROM customers WHERE id = $1`, id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Не вдалося видалити клієнта")
		return
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		writeError(w, http.StatusNotFound, "Клієнта не знайдено")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"deleted": true})
}

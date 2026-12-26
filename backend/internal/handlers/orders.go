package handlers

import (
	"database/sql"
	"errors"
	"net/http"
	"strings"

	"brexitrade/backend/internal/models"
)

func (s *Server) HandleAdminListOrders(w http.ResponseWriter, r *http.Request) {
	orders, err := s.listOrdersWithItems(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Не вдалося завантажити замовлення")
		return
	}
	me := currentUser(r)
	if me == nil || !me.HasPermission(models.PermCostsView) {
		for i := range orders {
			orders[i] = orders[i].WithoutCosts()
		}
	}
	writeJSON(w, http.StatusOK, orders)
}

type updateOrderStatusRequest struct {
	Status string `json:"status"`
}

var allowedOrderStatuses = map[string]bool{
	"Нове":       true,
	"В обробці":  true,
	"Відправлено": true,
	"Виконано":   true,
	"Скасовано":  true,
}

func (s *Server) HandleAdminUpdateOrderStatus(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req updateOrderStatusRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "Некоректні дані")
		return
	}
	status := strings.TrimSpace(req.Status)
	if !allowedOrderStatuses[status] {
		writeError(w, http.StatusBadRequest, "Недопустимий статус замовлення")
		return
	}

	var ord models.Order
	err := s.DB.GetContext(r.Context(), &ord, `UPDATE orders SET status = $1 WHERE id = $2 RETURNING *`, status, id)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "Замовлення не знайдено")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Не вдалося змінити статус замовлення")
		return
	}
	writeJSON(w, http.StatusOK, ord)
}

type updateOrderTTNRequest struct {
	TTNAndNote string `json:"ttnAndNote"`
}

func (s *Server) HandleAdminUpdateOrderTTN(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req updateOrderTTNRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "Некоректні дані")
		return
	}

	var ord models.Order
	err := s.DB.GetContext(r.Context(), &ord, `
		UPDATE orders SET ttn_and_note = $1 WHERE id = $2 RETURNING *
	`, strings.TrimSpace(req.TTNAndNote), id)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "Замовлення не знайдено")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Не вдалося зберегти ТТН")
		return
	}
	writeJSON(w, http.StatusOK, ord)
}

func (s *Server) HandleAdminDeleteOrder(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	res, err := s.DB.ExecContext(r.Context(), `DELETE FROM orders WHERE id = $1`, id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Не вдалося видалити замовлення")
		return
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		writeError(w, http.StatusNotFound, "Замовлення не знайдено")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"deleted": true})
}

package handlers

import (
	"database/sql"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"brexitrade/backend/internal/models"
)

func (s *Server) HandleAdminListCategories(w http.ResponseWriter, r *http.Request) {
	cats, err := s.listCategories(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Не вдалося завантажити категорії")
		return
	}
	writeJSON(w, http.StatusOK, cats)
}

type categoryInput struct {
	Name string `json:"name"`
	Icon string `json:"icon"`
}

func (s *Server) HandleAdminCreateCategory(w http.ResponseWriter, r *http.Request) {
	var req categoryInput
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "Некоректні дані категорії")
		return
	}
	name := strings.TrimSpace(req.Name)
	if name == "" {
		writeError(w, http.StatusBadRequest, "Введіть назву категорії")
		return
	}
	icon := strings.TrimSpace(req.Icon)
	if icon == "" {
		icon = "folder"
	}

	ctx := r.Context()
	var exists bool
	_ = s.DB.GetContext(ctx, &exists, `SELECT EXISTS(SELECT 1 FROM categories WHERE LOWER(TRIM(name)) = LOWER(TRIM($1)))`, name)
	if exists {
		writeError(w, http.StatusConflict, "Категорія з такою назвою вже існує!")
		return
	}

	var maxSort int
	_ = s.DB.GetContext(ctx, &maxSort, `SELECT COALESCE(MAX(sort_order), 0) + 1 FROM categories`)

	var cat models.Category
	err := s.DB.GetContext(ctx, &cat, `
		INSERT INTO categories (id, name, icon, subcategories, sort_order, created_at)
		VALUES ($1, $2, $3, '[]'::jsonb, $4, NOW())
		RETURNING *
	`, genID("cat"), name, icon, maxSort)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Не вдалося створити категорію")
		return
	}
	if cat.Subcategories == nil {
		cat.Subcategories = models.StringSlice{}
	}
	writeJSON(w, http.StatusCreated, cat)
}

func (s *Server) HandleAdminUpdateCategory(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req categoryInput
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "Некоректні дані")
		return
	}
	name := strings.TrimSpace(req.Name)
	if name == "" {
		writeError(w, http.StatusBadRequest, "Назва категорії не може бути порожньою")
		return
	}

	ctx := r.Context()
	var dup bool
	_ = s.DB.GetContext(ctx, &dup, `SELECT EXISTS(SELECT 1 FROM categories WHERE LOWER(TRIM(name)) = LOWER(TRIM($1)) AND id <> $2)`, name, id)
	if dup {
		writeError(w, http.StatusConflict, "Категорія з такою назвою вже існує!")
		return
	}

	var cat models.Category
	var err error
	if strings.TrimSpace(req.Icon) != "" {
		err = s.DB.GetContext(ctx, &cat, `UPDATE categories SET name = $1, icon = $2 WHERE id = $3 RETURNING *`, name, strings.TrimSpace(req.Icon), id)
	} else {
		err = s.DB.GetContext(ctx, &cat, `UPDATE categories SET name = $1 WHERE id = $2 RETURNING *`, name, id)
	}
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "Категорію не знайдено")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Не вдалося оновити категорію")
		return
	}
	writeJSON(w, http.StatusOK, cat)
}

func (s *Server) HandleAdminDeleteCategory(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	targetCatID := strings.TrimSpace(r.URL.Query().Get("moveTo"))

	ctx := r.Context()
	tx, err := s.DB.BeginTxx(ctx, nil)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Помилка транзакції")
		return
	}
	defer func() { _ = tx.Rollback() }()

	var totalCats int
	if err := tx.GetContext(ctx, &totalCats, `SELECT COUNT(*) FROM categories`); err != nil {
		writeError(w, http.StatusInternalServerError, "Помилка перевірки категорій")
		return
	}
	if totalCats <= 1 {
		writeError(w, http.StatusBadRequest, "У магазині повинна залишатися хоча б одна категорія!")
		return
	}

	var targetCat models.Category
	if targetCatID != "" && targetCatID != id {
		err = tx.GetContext(ctx, &targetCat, `SELECT * FROM categories WHERE id = $1`, targetCatID)
	} else {
		err = tx.GetContext(ctx, &targetCat, `SELECT * FROM categories WHERE id <> $1 ORDER BY sort_order ASC LIMIT 1`, id)
	}
	if err != nil {
		writeError(w, http.StatusBadRequest, "Не знайдено цільову категорію для перенесення товарів")
		return
	}

	fallbackSub := ""
	if len(targetCat.Subcategories) > 0 {
		fallbackSub = targetCat.Subcategories[0]
	}

	if _, err := tx.ExecContext(ctx, `
		UPDATE products SET category_id = $1, subcategory = $2, updated_at = NOW() WHERE category_id = $3
	`, targetCat.ID, fallbackSub, id); err != nil {
		writeError(w, http.StatusInternalServerError, "Помилка перенесення товарів")
		return
	}

	res, err := tx.ExecContext(ctx, `DELETE FROM categories WHERE id = $1`, id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Помилка видалення категорії")
		return
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		writeError(w, http.StatusNotFound, "Категорію не знайдено")
		return
	}

	if err := tx.Commit(); err != nil {
		writeError(w, http.StatusInternalServerError, "Помилка фіксації змін")
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{"deleted": true, "movedTo": targetCat.ID})
}

type addSubcategoryRequest struct {
	Name string `json:"name"`
}

func (s *Server) HandleAdminAddSubcategory(w http.ResponseWriter, r *http.Request) {
	catID := r.PathValue("id")
	var req addSubcategoryRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "Некоректні дані")
		return
	}
	subName := strings.TrimSpace(req.Name)
	if subName == "" {
		writeError(w, http.StatusBadRequest, "Введіть назву підкатегорії")
		return
	}

	ctx := r.Context()
	var cat models.Category
	if err := s.DB.GetContext(ctx, &cat, `SELECT * FROM categories WHERE id = $1`, catID); err != nil {
		writeError(w, http.StatusNotFound, "Категорію не знайдено")
		return
	}

	for _, existing := range cat.Subcategories {
		if strings.EqualFold(strings.TrimSpace(existing), subName) {
			writeError(w, http.StatusConflict, "Така підкатегорія вже є у цій категорії")
			return
		}
	}

	cat.Subcategories = append(cat.Subcategories, subName)
	if _, err := s.DB.ExecContext(ctx, `UPDATE categories SET subcategories = $1 WHERE id = $2`, cat.Subcategories, catID); err != nil {
		writeError(w, http.StatusInternalServerError, "Не вдалося додати підкатегорію")
		return
	}
	writeJSON(w, http.StatusOK, cat)
}

type renameSubcategoryRequest struct {
	Index   int    `json:"index"`
	NewName string `json:"newName"`
}

func (s *Server) HandleAdminRenameSubcategory(w http.ResponseWriter, r *http.Request) {
	catID := r.PathValue("id")
	var req renameSubcategoryRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "Некоректні дані")
		return
	}
	newName := strings.TrimSpace(req.NewName)
	if newName == "" {
		writeError(w, http.StatusBadRequest, "Введіть нову назву підкатегорії")
		return
	}

	ctx := r.Context()
	tx, err := s.DB.BeginTxx(ctx, nil)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Помилка транзакції")
		return
	}
	defer func() { _ = tx.Rollback() }()

	var cat models.Category
	if err := tx.GetContext(ctx, &cat, `SELECT * FROM categories WHERE id = $1 FOR UPDATE`, catID); err != nil {
		writeError(w, http.StatusNotFound, "Категорію не знайдено")
		return
	}
	if req.Index < 0 || req.Index >= len(cat.Subcategories) {
		writeError(w, http.StatusBadRequest, "Підкатегорію не знайдено")
		return
	}

	oldName := cat.Subcategories[req.Index]
	cat.Subcategories[req.Index] = newName

	if _, err := tx.ExecContext(ctx, `UPDATE categories SET subcategories = $1 WHERE id = $2`, cat.Subcategories, catID); err != nil {
		writeError(w, http.StatusInternalServerError, "Помилка оновлення підкатегорії")
		return
	}

	if _, err := tx.ExecContext(ctx, `
		UPDATE products SET subcategory = $1, updated_at = NOW()
		WHERE category_id = $2 AND subcategory = $3
	`, newName, catID, oldName); err != nil {
		writeError(w, http.StatusInternalServerError, "Помилка оновлення привʼязаних товарів")
		return
	}

	if err := tx.Commit(); err != nil {
		writeError(w, http.StatusInternalServerError, "Помилка збереження")
		return
	}
	writeJSON(w, http.StatusOK, cat)
}

func (s *Server) HandleAdminDeleteSubcategory(w http.ResponseWriter, r *http.Request) {
	catID := r.PathValue("id")
	idxStr := r.URL.Query().Get("index")
	idx, err := strconv.Atoi(idxStr)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Некоректний індекс підкатегорії")
		return
	}

	ctx := r.Context()
	tx, err := s.DB.BeginTxx(ctx, nil)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Помилка транзакції")
		return
	}
	defer func() { _ = tx.Rollback() }()

	var cat models.Category
	if err := tx.GetContext(ctx, &cat, `SELECT * FROM categories WHERE id = $1 FOR UPDATE`, catID); err != nil {
		writeError(w, http.StatusNotFound, "Категорію не знайдено")
		return
	}
	if idx < 0 || idx >= len(cat.Subcategories) {
		writeError(w, http.StatusBadRequest, "Підкатегорію не знайдено")
		return
	}

	removedSub := cat.Subcategories[idx]
	cat.Subcategories = append(cat.Subcategories[:idx], cat.Subcategories[idx+1:]...)

	fallbackSub := ""
	if len(cat.Subcategories) > 0 {
		fallbackSub = cat.Subcategories[0]
	}

	if _, err := tx.ExecContext(ctx, `UPDATE categories SET subcategories = $1 WHERE id = $2`, cat.Subcategories, catID); err != nil {
		writeError(w, http.StatusInternalServerError, "Помилка оновлення категорії")
		return
	}

	if _, err := tx.ExecContext(ctx, `
		UPDATE products SET subcategory = $1, updated_at = NOW()
		WHERE category_id = $2 AND subcategory = $3
	`, fallbackSub, catID, removedSub); err != nil {
		writeError(w, http.StatusInternalServerError, "Помилка оновлення товарів")
		return
	}

	if err := tx.Commit(); err != nil {
		writeError(w, http.StatusInternalServerError, "Помилка збереження")
		return
	}
	writeJSON(w, http.StatusOK, cat)
}

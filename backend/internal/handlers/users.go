package handlers

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"strings"

	"brexitrade/backend/internal/auth"
	"brexitrade/backend/internal/models"

	"github.com/jmoiron/sqlx"
)

func (s *Server) listAdminUsers(ctx context.Context) ([]models.AdminUser, error) {
	users := make([]models.AdminUser, 0)
	err := s.DB.SelectContext(ctx, &users, `SELECT * FROM admin_users ORDER BY created_at ASC`)
	if err != nil {
		return nil, err
	}
	for i := range users {
		if users[i].Permissions == nil {
			users[i].Permissions = models.StringSlice{}
		}
	}
	return users, nil
}

func countOtherActiveAdminsWithUsersPerm(ctx context.Context, ext sqlx.QueryerContext, excludeUserID string) (int, error) {
	users := make([]models.AdminUser, 0)
	if err := sqlx.SelectContext(ctx, ext, &users, `SELECT * FROM admin_users WHERE is_active = TRUE AND id <> $1`, excludeUserID); err != nil {
		return 0, err
	}
	cnt := 0
	for _, u := range users {
		if u.HasPermission(models.PermUsersManage) {
			cnt++
		}
	}
	return cnt, nil
}

type changeOwnPasswordRequest struct {
	CurrentPassword string `json:"currentPassword"`
	NewPassword     string `json:"newPassword"`
}

func (s *Server) HandleChangeOwnPassword(w http.ResponseWriter, r *http.Request) {
	me := currentUser(r)
	if me == nil {
		writeError(w, http.StatusUnauthorized, "Необхідна авторизація")
		return
	}

	var req changeOwnPasswordRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "Некоректні дані")
		return
	}

	if !auth.CheckPassword(req.CurrentPassword, me.PasswordHash) {
		writeError(w, http.StatusBadRequest, "Поточний пароль введено невірно")
		return
	}

	newHash, err := auth.HashPassword(req.NewPassword)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	_, err = s.DB.ExecContext(r.Context(), `
		UPDATE admin_users SET password_hash = $1, updated_at = NOW() WHERE id = $2
	`, newHash, me.ID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Не вдалося оновити пароль")
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{"updated": true})
}

func (s *Server) HandleAdminListUsers(w http.ResponseWriter, r *http.Request) {
	users, err := s.listAdminUsers(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Не вдалося завантажити список користувачів")
		return
	}
	writeJSON(w, http.StatusOK, users)
}

type upsertAdminUserRequest struct {
	Username    string   `json:"username"`
	DisplayName string   `json:"displayName"`
	RoleLabel   string   `json:"roleLabel"`
	Password    string   `json:"password"`
	Permissions []string `json:"permissions"`
	IsActive    *bool    `json:"isActive"`
}

func (s *Server) HandleAdminCreateUser(w http.ResponseWriter, r *http.Request) {
	var req upsertAdminUserRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "Некоректні дані користувача")
		return
	}

	username := strings.TrimSpace(req.Username)
	if len(username) < 2 {
		writeError(w, http.StatusBadRequest, "Логін має містити щонайменше 2 символи")
		return
	}
	displayName := strings.TrimSpace(req.DisplayName)
	if displayName == "" {
		displayName = username
	}
	roleLabel := strings.TrimSpace(req.RoleLabel)
	if roleLabel == "" {
		roleLabel = "Менеджер"
	}

	perms := models.SanitizePermissions(req.Permissions)
	if len(perms) == 0 {
		writeError(w, http.StatusBadRequest, "Оберіть хоча б одне право доступу для користувача")
		return
	}

	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	isActive := true
	if req.IsActive != nil {
		isActive = *req.IsActive
	}

	ctx := r.Context()
	var exists bool
	_ = s.DB.GetContext(ctx, &exists, `SELECT EXISTS(SELECT 1 FROM admin_users WHERE LOWER(TRIM(username)) = LOWER(TRIM($1)))`, username)
	if exists {
		writeError(w, http.StatusConflict, "Користувач із таким логіном вже існує!")
		return
	}

	var created models.AdminUser
	err = s.DB.GetContext(ctx, &created, `
		INSERT INTO admin_users (
			id, username, display_name, role_label, password_hash, permissions, is_active, created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, NOW(), NOW()
		) RETURNING *
	`, genID("usr"), username, displayName, roleLabel, hash, perms, isActive)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Не вдалося створити користувача: "+err.Error())
		return
	}

	writeJSON(w, http.StatusCreated, created)
}

func (s *Server) HandleAdminUpdateUser(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	me := currentUser(r)

	var req upsertAdminUserRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "Некоректні дані користувача")
		return
	}

	username := strings.TrimSpace(req.Username)
	if len(username) < 2 {
		writeError(w, http.StatusBadRequest, "Логін має містити щонайменше 2 символи")
		return
	}
	displayName := strings.TrimSpace(req.DisplayName)
	if displayName == "" {
		displayName = username
	}
	roleLabel := strings.TrimSpace(req.RoleLabel)
	if roleLabel == "" {
		roleLabel = "Менеджер"
	}

	perms := models.SanitizePermissions(req.Permissions)
	if len(perms) == 0 {
		writeError(w, http.StatusBadRequest, "Оберіть хоча б одне право доступу для користувача")
		return
	}

	isActive := true
	if req.IsActive != nil {
		isActive = *req.IsActive
	}

	hasUsersPerm := false
	for _, p := range perms {
		if p == models.PermUsersManage {
			hasUsersPerm = true
			break
		}
	}

	if me != nil && me.ID == id {
		if !isActive {
			writeError(w, http.StatusBadRequest, "Ви не можете вимкнути власний обліковий запис!")
			return
		}
		if !hasUsersPerm {
			writeError(w, http.StatusBadRequest, "Ви не можете зняти з себе право керування користувачами!")
			return
		}
	}

	ctx := r.Context()
	if !isActive || !hasUsersPerm {
		otherAdmins, err := countOtherActiveAdminsWithUsersPerm(ctx, s.DB, id)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "Помилка перевірки адміністраторів")
			return
		}
		if otherAdmins == 0 {
			writeError(w, http.StatusBadRequest, "У системі повинен залишатися хоча б один активний адміністратор із правом керування користувачами!")
			return
		}
	}

	var dup bool
	_ = s.DB.GetContext(ctx, &dup, `SELECT EXISTS(SELECT 1 FROM admin_users WHERE LOWER(TRIM(username)) = LOWER(TRIM($1)) AND id <> $2)`, username, id)
	if dup {
		writeError(w, http.StatusConflict, "Інший користувач вже використовує цей логін!")
		return
	}

	var updated models.AdminUser
	if strings.TrimSpace(req.Password) != "" {
		hash, err := auth.HashPassword(req.Password)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		err = s.DB.GetContext(ctx, &updated, `
			UPDATE admin_users SET
				username = $1, display_name = $2, role_label = $3,
				password_hash = $4, permissions = $5, is_active = $6, updated_at = NOW()
			WHERE id = $7
			RETURNING *
		`, username, displayName, roleLabel, hash, perms, isActive, id)
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, http.StatusNotFound, "Користувача не знайдено")
			return
		}
		if err != nil {
			writeError(w, http.StatusInternalServerError, "Помилка оновлення користувача")
			return
		}
	} else {
		err := s.DB.GetContext(ctx, &updated, `
			UPDATE admin_users SET
				username = $1, display_name = $2, role_label = $3,
				permissions = $4, is_active = $5, updated_at = NOW()
			WHERE id = $6
			RETURNING *
		`, username, displayName, roleLabel, perms, isActive, id)
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, http.StatusNotFound, "Користувача не знайдено")
			return
		}
		if err != nil {
			writeError(w, http.StatusInternalServerError, "Помилка оновлення користувача")
			return
		}
	}

	writeJSON(w, http.StatusOK, updated)
}

func (s *Server) HandleAdminDeleteUser(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	me := currentUser(r)
	if me != nil && me.ID == id {
		writeError(w, http.StatusBadRequest, "Ви не можете видалити власний обліковий запис!")
		return
	}

	ctx := r.Context()
	otherAdmins, err := countOtherActiveAdminsWithUsersPerm(ctx, s.DB, id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Помилка перевірки адміністраторів")
		return
	}
	if otherAdmins == 0 {
		writeError(w, http.StatusBadRequest, "Неможливо видалити останнього активного адміністратора!")
		return
	}

	res, err := s.DB.ExecContext(ctx, `DELETE FROM admin_users WHERE id = $1`, id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Не вдалося видалити користувача")
		return
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		writeError(w, http.StatusNotFound, "Користувача не знайдено")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"deleted": true})
}

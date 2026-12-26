package handlers

import (
	"log"
	"net/http"
	"time"

	"brexitrade/backend/internal/auth"
)

func (s *Server) Router() http.Handler {
	mux := http.NewServeMux()
	admin := func(h http.HandlerFunc) http.HandlerFunc {
		return auth.RequireAdmin(s.Cfg.TokenSecret, h)
	}

	// Public Storefront & Auth endpoints
	mux.HandleFunc("GET /api/health", s.HandleHealth)
	mux.HandleFunc("GET /api/storefront", s.HandleGetStorefront)
	mux.HandleFunc("POST /api/orders", s.HandleCreatePublicOrder)
	mux.HandleFunc("POST /api/auth/login", s.HandleAdminLogin)
	mux.HandleFunc("GET /api/auth/verify", admin(s.HandleAdminVerify))

	// Protected Admin ERP / CRM endpoints
	mux.HandleFunc("GET /api/admin/bootstrap", admin(s.HandleAdminBootstrap))
	mux.HandleFunc("GET /api/admin/backup", admin(s.HandleAdminExportBackup))
	mux.HandleFunc("POST /api/admin/restore", admin(s.HandleAdminRestoreBackup))

	// Products & Warehouse
	mux.HandleFunc("GET /api/admin/products", admin(s.HandleAdminListProducts))
	mux.HandleFunc("POST /api/admin/products", admin(s.HandleAdminCreateProduct))
	mux.HandleFunc("PUT /api/admin/products/{id}", admin(s.HandleAdminUpdateProduct))
	mux.HandleFunc("DELETE /api/admin/products/{id}", admin(s.HandleAdminDeleteProduct))
	mux.HandleFunc("POST /api/admin/products/bulk-discount", admin(s.HandleAdminBulkDiscount))
	mux.HandleFunc("PATCH /api/admin/products/{id}/discount", admin(s.HandleAdminQuickDiscount))
	mux.HandleFunc("PATCH /api/admin/products/{id}/costs", admin(s.HandleAdminQuickCosts))
	mux.HandleFunc("POST /api/admin/products/import", admin(s.HandleAdminImportProducts))

	// Categories & Subcategories
	mux.HandleFunc("GET /api/admin/categories", admin(s.HandleAdminListCategories))
	mux.HandleFunc("POST /api/admin/categories", admin(s.HandleAdminCreateCategory))
	mux.HandleFunc("PATCH /api/admin/categories/{id}", admin(s.HandleAdminUpdateCategory))
	mux.HandleFunc("DELETE /api/admin/categories/{id}", admin(s.HandleAdminDeleteCategory))
	mux.HandleFunc("POST /api/admin/categories/{id}/subcategories", admin(s.HandleAdminAddSubcategory))
	mux.HandleFunc("PUT /api/admin/categories/{id}/subcategories", admin(s.HandleAdminRenameSubcategory))
	mux.HandleFunc("DELETE /api/admin/categories/{id}/subcategories", admin(s.HandleAdminDeleteSubcategory))

	// Orders
	mux.HandleFunc("GET /api/admin/orders", admin(s.HandleAdminListOrders))
	mux.HandleFunc("PATCH /api/admin/orders/{id}/status", admin(s.HandleAdminUpdateOrderStatus))
	mux.HandleFunc("PATCH /api/admin/orders/{id}/ttn", admin(s.HandleAdminUpdateOrderTTN))
	mux.HandleFunc("DELETE /api/admin/orders/{id}", admin(s.HandleAdminDeleteOrder))

	// CRM Customers
	mux.HandleFunc("GET /api/admin/customers", admin(s.HandleAdminListCustomers))
	mux.HandleFunc("POST /api/admin/customers", admin(s.HandleAdminCreateCustomer))
	mux.HandleFunc("PATCH /api/admin/customers/{id}/note", admin(s.HandleAdminUpdateCustomerNote))
	mux.HandleFunc("DELETE /api/admin/customers/{id}", admin(s.HandleAdminDeleteCustomer))

	// Storefront Design
	mux.HandleFunc("GET /api/admin/design", admin(s.HandleAdminGetDesign))
	mux.HandleFunc("PUT /api/admin/design", admin(s.HandleAdminUpdateDesign))
	mux.HandleFunc("POST /api/admin/design/reset", admin(s.HandleAdminResetDesign))

	// Financial Analytics
	mux.HandleFunc("GET /api/admin/analytics", admin(s.HandleAdminGetAnalytics))

	return s.withCORS(withLogging(mux))
}

func (s *Server) withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := s.Cfg.AllowedOrigins
		if origin == "" {
			origin = "*"
		}
		w.Header().Set("Access-Control-Allow-Origin", origin)
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (sr *statusRecorder) WriteHeader(code int) {
	sr.status = code
	sr.ResponseWriter.WriteHeader(code)
}

func withLogging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)
		log.Printf("[api] %s %s -> %d (%s)", r.Method, r.URL.Path, rec.status, time.Since(start).Round(time.Millisecond))
	})
}

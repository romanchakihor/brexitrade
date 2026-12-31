package handlers

import (
	"log"
	"net/http"
	"time"

	"brexitrade/backend/internal/models"
)

func (s *Server) Router() http.Handler {
	mux := http.NewServeMux()

	anyAuth := s.requireAuth()
	canProducts := s.requireAuth(models.PermProductsManage)
	canProductsRead := s.requireAuth(models.PermProductsManage, models.PermCategoriesManage, models.PermAnalyticsView)
	canCostsEdit := s.requireAllPerms(models.PermCostsView)
	canCategories := s.requireAuth(models.PermCategoriesManage)
	canOrders := s.requireAuth(models.PermOrdersManage)
	canCRM := s.requireAuth(models.PermCRMManage)
	canDesign := s.requireAuth(models.PermDesignManage)
	canAnalytics := s.requireAuth(models.PermAnalyticsView)
	canUsers := s.requireAuth(models.PermUsersManage)
	canHomeShare := s.requireAuth(models.PermUsersManage, models.PermHomeShareManage)

	// Public Storefront & Auth endpoints
	mux.HandleFunc("GET /api/health", s.HandleHealth)
	mux.HandleFunc("GET /api/storefront", s.HandleGetStorefront)
	mux.HandleFunc("POST /api/orders", s.HandleCreatePublicOrder)
	mux.HandleFunc("POST /api/auth/login", s.HandleAdminLogin)
	mux.HandleFunc("POST /api/auth/logout", s.HandleAdminLogout)
	mux.HandleFunc("GET /api/auth/verify", anyAuth(s.HandleAdminVerify))
	mux.HandleFunc("POST /api/auth/change-password", anyAuth(s.HandleChangeOwnPassword))

	// Protected Admin ERP / CRM endpoints
	mux.HandleFunc("GET /api/admin/bootstrap", anyAuth(s.HandleAdminBootstrap))
	mux.HandleFunc("GET /api/admin/backup", canUsers(s.HandleAdminExportBackup))
	mux.HandleFunc("POST /api/admin/restore", canUsers(s.HandleAdminRestoreBackup))

	// Users & RBAC Permissions Management
	mux.HandleFunc("GET /api/admin/users", canUsers(s.HandleAdminListUsers))
	mux.HandleFunc("POST /api/admin/users", canUsers(s.HandleAdminCreateUser))
	mux.HandleFunc("PUT /api/admin/users/{id}", canUsers(s.HandleAdminUpdateUser))
	mux.HandleFunc("DELETE /api/admin/users/{id}", canUsers(s.HandleAdminDeleteUser))

	// Products, Warehouse & QR / Barcode Scanner
	mux.HandleFunc("GET /api/admin/products", canProductsRead(s.HandleAdminListProducts))
	mux.HandleFunc("GET /api/admin/products/lookup", canProducts(s.HandleAdminLookupProductByCode))
	mux.HandleFunc("POST /api/admin/products", canProducts(s.HandleAdminCreateProduct))
	mux.HandleFunc("PUT /api/admin/products/{id}", canProducts(s.HandleAdminUpdateProduct))
	mux.HandleFunc("DELETE /api/admin/products/{id}", canProducts(s.HandleAdminDeleteProduct))
	mux.HandleFunc("PATCH /api/admin/products/{id}/stock", canProducts(s.HandleAdminAdjustProductStock))
	mux.HandleFunc("POST /api/admin/products/bulk-discount", canProducts(s.HandleAdminBulkDiscount))
	mux.HandleFunc("PATCH /api/admin/products/{id}/discount", canProducts(s.HandleAdminQuickDiscount))
	mux.HandleFunc("PATCH /api/admin/products/{id}/costs", canCostsEdit(s.HandleAdminQuickCosts))
	mux.HandleFunc("POST /api/admin/products/import", canProducts(s.HandleAdminImportProducts))

	// Categories & Subcategories
	mux.HandleFunc("GET /api/admin/categories", anyAuth(s.HandleAdminListCategories))
	mux.HandleFunc("POST /api/admin/categories", canCategories(s.HandleAdminCreateCategory))
	mux.HandleFunc("PATCH /api/admin/categories/{id}", canCategories(s.HandleAdminUpdateCategory))
	mux.HandleFunc("DELETE /api/admin/categories/{id}", canCategories(s.HandleAdminDeleteCategory))
	mux.HandleFunc("POST /api/admin/categories/{id}/subcategories", canCategories(s.HandleAdminAddSubcategory))
	mux.HandleFunc("PUT /api/admin/categories/{id}/subcategories", canCategories(s.HandleAdminRenameSubcategory))
	mux.HandleFunc("DELETE /api/admin/categories/{id}/subcategories", canCategories(s.HandleAdminDeleteSubcategory))

	// Orders
	mux.HandleFunc("GET /api/admin/orders", canOrders(s.HandleAdminListOrders))
	mux.HandleFunc("PATCH /api/admin/orders/{id}/status", canOrders(s.HandleAdminUpdateOrderStatus))
	mux.HandleFunc("PATCH /api/admin/orders/{id}/ttn", canOrders(s.HandleAdminUpdateOrderTTN))
	mux.HandleFunc("DELETE /api/admin/orders/{id}", canOrders(s.HandleAdminDeleteOrder))

	// CRM Customers
	mux.HandleFunc("GET /api/admin/customers", canCRM(s.HandleAdminListCustomers))
	mux.HandleFunc("POST /api/admin/customers", canCRM(s.HandleAdminCreateCustomer))
	mux.HandleFunc("PATCH /api/admin/customers/{id}/note", canCRM(s.HandleAdminUpdateCustomerNote))
	mux.HandleFunc("DELETE /api/admin/customers/{id}", canCRM(s.HandleAdminDeleteCustomer))

	// Storefront Design
	mux.HandleFunc("GET /api/admin/design", canDesign(s.HandleAdminGetDesign))
	mux.HandleFunc("PUT /api/admin/design", canDesign(s.HandleAdminUpdateDesign))
	mux.HandleFunc("POST /api/admin/design/reset", canDesign(s.HandleAdminResetDesign))

	// Financial Analytics
	mux.HandleFunc("GET /api/admin/analytics", canAnalytics(s.HandleAdminGetAnalytics))

	// HomeShare Cloud Folder (accessible from anywhere + multi-GB chunked uploads & HTTP Range video streaming)
	mux.HandleFunc("GET /api/admin/homeshare/list", canHomeShare(s.HandleHomeShareList))
	mux.HandleFunc("POST /api/admin/homeshare/mkdir", canHomeShare(s.HandleHomeShareMkdir))
	mux.HandleFunc("POST /api/admin/homeshare/rename", canHomeShare(s.HandleHomeShareRename))
	mux.HandleFunc("POST /api/admin/homeshare/delete", canHomeShare(s.HandleHomeShareDelete))
	mux.HandleFunc("POST /api/admin/homeshare/upload/init", canHomeShare(s.HandleHomeShareUploadInit))
	mux.HandleFunc("POST /api/admin/homeshare/upload/chunk", canHomeShare(s.HandleHomeShareUploadChunk))
	mux.HandleFunc("POST /api/admin/homeshare/upload/complete", canHomeShare(s.HandleHomeShareUploadComplete))
	mux.HandleFunc("POST /api/admin/homeshare/upload/abort", canHomeShare(s.HandleHomeShareUploadAbort))
	mux.HandleFunc("GET /api/admin/homeshare/download", canHomeShare(s.HandleHomeShareDownload))
	mux.HandleFunc("POST /api/admin/homeshare/zip/prepare", canHomeShare(s.HandleHomeShareZipPrepare))
	mux.HandleFunc("GET /api/admin/homeshare/zip", canHomeShare(s.HandleHomeShareZip))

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

package http

import (
	"back-end/pkg/middleware"
	"net/http"
)

func NewRouter(
	authHandler *AuthHandler,
	userHandler *UserHandler,
	woHandler *WorkOrderHandler,
) http.Handler {

	mux := http.NewServeMux()

	// ------------------------------
	// AUTH ROUTES
	// ------------------------------
	mux.HandleFunc("POST /api/v1/auth/login", authHandler.Login)

	// ------------------------------
	// USER ROUTES
	// ------------------------------
	mux.Handle("GET /api/v1/users",
		middleware.VerifyToken(http.HandlerFunc(userHandler.GetAll)),
	)

	mux.Handle("GET /api/v1/users/{id}",
		middleware.VerifyToken(http.HandlerFunc(userHandler.GetByID)),
	)

	mux.Handle("POST /api/v1/users",
		middleware.VerifyToken(http.HandlerFunc(userHandler.Create)),
	)

	// ------------------------------
	// WORK ORDER ROUTES
	// ------------------------------

	// List WorkOrders
	mux.Handle("GET /api/v1/workorders",
		middleware.VerifyToken(http.HandlerFunc(woHandler.List)),
	)

	// Get WorkOrder by ID
	mux.Handle("GET /api/v1/workorders/{id}",
		middleware.VerifyToken(http.HandlerFunc(woHandler.GetByID)),
	)

	// Create WorkOrder
	mux.Handle("POST /api/v1/workorders",
		middleware.VerifyToken(http.HandlerFunc(woHandler.Create)),
	)

	// Update Status
	mux.Handle("PUT /api/v1/workorders/{id}/status",
		middleware.VerifyToken(http.HandlerFunc(woHandler.UpdateStatus)),
	)

	// Delete WorkOrder
	mux.Handle("DELETE /api/v1/workorders/{id}",
		middleware.VerifyToken(http.HandlerFunc(woHandler.Delete)),
	)

	// ------------------------------
	// 404 fallback
	// ------------------------------
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.NotFound(w, r)
	})

	// ------------------------------
	// Global middleware
	// ------------------------------
	return middleware.CORS(
		middleware.Recover(
			middleware.Logger(mux),
		),
	)
}

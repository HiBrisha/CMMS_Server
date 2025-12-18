package server

import (
	httpRouter "back-end/internal/interface/http"
	"net/http"
)

func NewRouter(
	authHandler *httpRouter.AuthHandler,
	userHandler *httpRouter.UserHandler,
	woHandler *httpRouter.WorkOrderHandler,
) http.Handler {

	return httpRouter.NewRouter(
		authHandler,
		userHandler,
		woHandler,
	)
}

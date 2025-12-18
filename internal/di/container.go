package di

import (
	"database/sql"

	"back-end/internal/infrastructure/logger"
	"back-end/internal/interface/http"
	"back-end/internal/repository"
	"back-end/internal/usecase"
)

type Container struct {
	DB  *sql.DB
	Log *logger.Logger

	// Usecases
	UserUsecase      *usecase.UserUsecase
	AuthUsecase      *usecase.AuthUsecase
	WorkOrderUsecase *usecase.WorkOrderUsecase

	// Handlers
	UserHandler      *http.UserHandler
	AuthHandler      *http.AuthHandler
	WorkOrderHandler *http.WorkOrderHandler
}

func NewContainer(db *sql.DB, log *logger.Logger) *Container {

	// ========== Repository Layer ==========
	userRepo := repository.NewUserRepository(db)
	authRepo := repository.NewAuthRepository(db)
	workOrderRepo := repository.NewWorkOrderRepository(db)

	// ========== Usecase Layer ==========
	userUC := usecase.NewUserUsecase(userRepo, log)
	authUC := usecase.NewAuthUsecase(authRepo, "ACCESS_SECRET", "REFRESH_SECRET", log)
	workOrderUC := usecase.NewWorkOrderUsecase(workOrderRepo, log)

	// ========== Handler Layer ==========
	userHandler := http.NewUserHandler(userUC, log)
	authHandler := http.NewAuthHandler(authUC, log)
	workOrderHandler := http.NewWorkOrderHandler(workOrderUC, log)

	// ========== Build Container ==========
	return &Container{
		DB:               db,
		Log:              log,
		UserUsecase:      userUC,
		AuthUsecase:      authUC,
		WorkOrderUsecase: workOrderUC,
		UserHandler:      userHandler,
		AuthHandler:      authHandler,
		WorkOrderHandler: workOrderHandler,
	}
}

package usecase

import (
	"errors"
	"time"

	"back-end/internal/domain"
	"back-end/internal/infrastructure/logger"
)

var (
	ErrWorkOrderNotFound = errors.New("workorder not found")
	ErrInvalidStatus     = errors.New("invalid status")
)

type WorkOrderUsecase struct {
	repo domain.WorkOrderRepository
	log  *logger.Logger
}

func NewWorkOrderUsecase(repo domain.WorkOrderRepository, log *logger.Logger) *WorkOrderUsecase {
	return &WorkOrderUsecase{repo: repo, log: log}
}

func (uc *WorkOrderUsecase) CreateWorkOrder(w *domain.WorkOrder) error {
	uc.log.Info("CreateWorkOrder called" + w.ID)

	// Validate input
	if w.ID == "" {
		uc.log.Warn("CreateWorkOrder: empty id")
		return errors.New("id cannot be empty")
	}

	if w.Performer == "" {
		uc.log.Warn("CreateWorkOrder: empty performer")
		return errors.New("performer cannot be empty")
	}

	// Business rule: default status
	if w.Status == "" {
		w.Status = "Created"
	}

	now := time.Now()
	w.CreatedAt = &now

	err := uc.repo.Create(w)
	if err != nil {
		uc.log.Error("CreateWorkOrder failed" + w.ID + err.Error())
		return err
	}

	uc.log.Info("CreateWorkOrder success" + w.ID)
	return nil
}

func (uc *WorkOrderUsecase) GetByID(id string) (*domain.WorkOrder, error) {
	uc.log.Info("GetByID called" + id)

	wo, err := uc.repo.GetByID(id)
	if err != nil {
		uc.log.Error("GetByID failed" + id + err.Error())
		return nil, err
	}

	if wo == nil {
		uc.log.Warn("GetByID: not found" + id)
		return nil, ErrWorkOrderNotFound
	}

	uc.log.Info("GetByID success" + id)
	return wo, nil
}

func (uc *WorkOrderUsecase) List(limit, offset int) ([]domain.WorkOrder, error) {
	uc.log.Info("List called %d offset %d", limit, offset)

	if limit <= 0 {
		limit = 20
	}

	list, err := uc.repo.List(limit, offset)
	if err != nil {
		uc.log.Error("List failed error %s", err)
		return nil, err
	}

	uc.log.Info("List success count %d", len(list))
	return list, nil
}

func (uc *WorkOrderUsecase) UpdateStatus(id string, newStatus string) error {
	uc.log.Info("UpdateStatus called id %s newStatus %s", id, newStatus)

	wo, err := uc.repo.GetByID(id)
	if err != nil {
		uc.log.Error("UpdateStatus: repo.GetByID failed id %s error %s", id, err)
		return err
	}
	if wo == nil {
		uc.log.Warn("UpdateStatus: workorder not found" + id)
		return ErrWorkOrderNotFound
	}

	// Allowed transitions
	allowed := map[string][]string{
		"Created":    {"InProgress", "Cancelled"},
		"InProgress": {"Completed", "Cancelled"},
		"Completed":  {},
		"Cancelled":  {},
	}

	valid := false
	for _, s := range allowed[wo.Status] {
		if s == newStatus {
			valid = true
			break
		}
	}

	if !valid {
		uc.log.Warn("UpdateStatus: invalid transition"+id,
			"currentStatus", wo.Status,
			"newStatus", newStatus,
		)
		return ErrInvalidStatus
	}

	err = uc.repo.UpdateStatus(id, newStatus)
	if err != nil {
		uc.log.Error("UpdateStatus failed" + id + err.Error())
		return err
	}

	uc.log.Info("UpdateStatus success" + id + newStatus)
	return nil
}

func (uc *WorkOrderUsecase) DeleteWorkOrder(id string) error {
	uc.log.Info("DeleteWorkOrder called" + id)

	wo, err := uc.repo.GetByID(id)
	if err != nil {
		uc.log.Error("DeleteWorkOrder: repo.GetByID failed" + id + err.Error())
		return err
	}
	if wo == nil {
		uc.log.Warn("DeleteWorkOrder: not found" + id)
		return ErrWorkOrderNotFound
	}

	err = uc.repo.Delete(id)
	if err != nil {
		uc.log.Error("DeleteWorkOrder failed" + id + err.Error())
		return err
	}

	uc.log.Info("DeleteWorkOrder success" + id)
	return nil
}

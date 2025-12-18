package http

import (
	"encoding/json"
	"net/http"
	"strconv"

	"back-end/internal/domain"
	"back-end/internal/infrastructure/logger"
	"back-end/internal/usecase"
)

type WorkOrderHandler struct {
	uc  *usecase.WorkOrderUsecase
	log *logger.Logger
}

func NewWorkOrderHandler(uc *usecase.WorkOrderUsecase, log *logger.Logger) *WorkOrderHandler {
	return &WorkOrderHandler{uc: uc, log: log}
}

// Create WorkOrder
func (h *WorkOrderHandler) Create(w http.ResponseWriter, r *http.Request) {
	var wo domain.WorkOrder
	if err := json.NewDecoder(r.Body).Decode(&wo); err != nil {
		h.log.Error("CreateWorkOrder: invalid input" + err.Error())
		writeError(w, "invalid input", http.StatusBadRequest)
		return
	}

	if err := h.uc.CreateWorkOrder(&wo); err != nil {
		h.log.Error("CreateWorkOrder failed" + err.Error())
		writeError(w, err.Error(), http.StatusBadRequest)
		return
	}

	h.log.Info("WorkOrder created" + wo.ID)
	writeJSON(w, wo, http.StatusCreated)
}

// Get WorkOrder by ID
func (h *WorkOrderHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		h.log.Warn("GetByID: missing id")
		writeError(w, "missing id", http.StatusBadRequest)
		return
	}

	wo, err := h.uc.GetByID(id)
	if err != nil {
		h.log.Error("GetByID failed" + id + err.Error())
		writeError(w, err.Error(), http.StatusNotFound)
		return
	}

	h.log.Info("WorkOrder fetched" + id)
	writeJSON(w, wo, http.StatusOK)
}

// List WorkOrders
func (h *WorkOrderHandler) List(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))

	list, err := h.uc.List(limit, offset)
	if err != nil {
		h.log.Error("List WorkOrders failed" + err.Error())
		writeError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	h.log.Info("WorkOrders list fetched %d", len(list))
	writeJSON(w, list, http.StatusOK)
}

// UpdateStatus
func (h *WorkOrderHandler) UpdateStatus(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		h.log.Warn("UpdateStatus: missing id")
		writeError(w, "missing id", http.StatusBadRequest)
		return
	}

	var payload struct {
		Status string `json:"status"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		h.log.Error("UpdateStatus: invalid input" + err.Error())
		writeError(w, "invalid input", http.StatusBadRequest)
		return
	}

	if err := h.uc.UpdateStatus(id, payload.Status); err != nil {
		h.log.Error("UpdateStatus failed" + id + err.Error())
		writeError(w, err.Error(), http.StatusBadRequest)
		return
	}

	h.log.Info("WorkOrder status updated "+id, "status", payload.Status)
	writeJSON(w, map[string]string{"message": "status updated"}, http.StatusOK)
}

// Delete WorkOrder
func (h *WorkOrderHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		h.log.Warn("DeleteWorkOrder: missing id")
		writeError(w, "missing id", http.StatusBadRequest)
		return
	}

	if err := h.uc.DeleteWorkOrder(id); err != nil {
		h.log.Error("DeleteWorkOrder failed"+id, "error", err)
		writeError(w, err.Error(), http.StatusNotFound)
		return
	}

	h.log.Info("WorkOrder deleted" + id)
	writeJSON(w, map[string]string{"message": "deleted"}, http.StatusOK)
}

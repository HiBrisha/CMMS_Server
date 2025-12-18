package domain

import "time"

// WorkOrder is the entity representing maintenance work orders.
type WorkOrder struct {
	ID              string     `json:"id"`
	Performer       string     `json:"performer"`
	MaintenanceType string     `json:"maintenance_type"`
	EquipmentID     string     `json:"equipment_id"`
	CauseCode       string     `json:"cause_code"`
	StartTime       *time.Time `json:"start_time"`
	EndTime         *time.Time `json:"end_time"`
	InProduction    string     `json:"in_production"`
	Description     string     `json:"description"`
	Status          string     `json:"status"`
	CreatedAt       *time.Time `json:"created_at"`
}

// WorkOrderRepository defines behaviors required to interact with work order data storage.
type WorkOrderRepository interface {
	Create(w *WorkOrder) error
	GetByID(id string) (*WorkOrder, error)
	UpdateStatus(id string, status string) error
	List(limit int, offset int) ([]WorkOrder, error)
	Delete(id string) error
}

// WorkOrderFilter is used for searching / filtering work orders.
type WorkOrderFilter struct {
	Performer       string
	EquipmentID     string
	MaintenanceType string
	Status          string
	DateFrom        *time.Time
	DateTo          *time.Time
}

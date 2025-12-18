package repository

import (
	"database/sql"
	"errors"
	"time"

	"back-end/internal/domain"
)

type workOrderRepository struct {
	db *sql.DB
}

func NewWorkOrderRepository(db *sql.DB) domain.WorkOrderRepository {
	return &workOrderRepository{db: db}
}

// Create
func (r *workOrderRepository) Create(w *domain.WorkOrder) error {
	query := `
		INSERT INTO [eng].[dbo].[maintenances] (
			id, performer, maintenance_type, equipment_id, cause_code,
			start_time, end_time, in_production, description, status, created_at
		)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`

	_, err := r.db.Exec(
		query,
		w.ID, w.Performer, w.MaintenanceType, w.EquipmentID, w.CauseCode,
		w.StartTime, w.EndTime, w.InProduction, w.Description, w.Status,
		time.Now(),
	)

	return err
}

// GetByID
func (r *workOrderRepository) GetByID(id string) (*domain.WorkOrder, error) {
	query := `
		SELECT id, performer, maintenance_type, equipment_id, cause_code,
		       start_time, end_time, in_production, description, status, created_at
		FROM [eng].[dbo].[maintenances] WHERE id = ?
	`

	row := r.db.QueryRow(query, id)

	var wo domain.WorkOrder
	err := row.Scan(
		&wo.ID, &wo.Performer, &wo.MaintenanceType, &wo.EquipmentID, &wo.CauseCode,
		&wo.StartTime, &wo.EndTime, &wo.InProduction, &wo.Description,
		&wo.Status, &wo.CreatedAt,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}

	return &wo, err
}

// UpdateStatus
func (r *workOrderRepository) UpdateStatus(id string, status string) error {
	query := `UPDATE [eng].[dbo].[maintenances] SET status = ? WHERE id = ?`
	_, err := r.db.Exec(query, status, id)
	return err
}

// List
func (r *workOrderRepository) List(limit int, offset int) ([]domain.WorkOrder, error) {
	query := `
		SELECT id, performer, maintenance_type, equipment_id, cause_code,
		       start_time, end_time, in_production, description, status, created_at
		FROM [eng].[dbo].[maintenances]
		ORDER BY created_at DESC
		OFFSET @p1 ROWS
		FETCH NEXT @p2 ROWS ONLY;
	`

	rows, err := r.db.Query(query, offset, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []domain.WorkOrder{}

	for rows.Next() {
		var wo domain.WorkOrder
		err := rows.Scan(
			&wo.ID, &wo.Performer, &wo.MaintenanceType, &wo.EquipmentID, &wo.CauseCode,
			&wo.StartTime, &wo.EndTime, &wo.InProduction, &wo.Description,
			&wo.Status, &wo.CreatedAt,
		)
		if err != nil {
			return nil, err
		}

		list = append(list, wo)
	}

	return list, nil
}

// Delete
func (r *workOrderRepository) Delete(id string) error {
	_, err := r.db.Exec(`DELETE FROM [eng].[dbo].[maintenances] WHERE id = ?`, id)
	return err
}

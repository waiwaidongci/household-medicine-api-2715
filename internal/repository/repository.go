package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"household-medicine-api/internal/model"
)

type Repository interface {
	Create(ctx context.Context, medicine *model.Medicine) (*model.Medicine, error)
	GetByID(ctx context.Context, id int64) (*model.Medicine, error)
	List(ctx context.Context, filter ListFilter) ([]model.Medicine, int64, error)
	Update(ctx context.Context, medicine *model.Medicine) (*model.Medicine, error)
	Delete(ctx context.Context, id int64) error
	UpdateQuantity(ctx context.Context, id int64, quantity int) (*model.Medicine, error)
	AdjustQuantity(ctx context.Context, id int64, delta int) (*model.Medicine, error)
	MarkNearExpiry(ctx context.Context, id int64, nearExpiry bool) (*model.Medicine, error)
}

type ListFilter struct {
	Location string
	Page     int
	PageSize int
}

type SQLiteRepository struct {
	db *sql.DB
}

func NewSQLiteRepository(db *sql.DB) *SQLiteRepository {
	return &SQLiteRepository{db: db}
}

const medicineColumns = `
	id, name, purpose, expiry_date, storage_location,
	quantity, notes, is_near_expiry, created_at, updated_at
`

func (r *SQLiteRepository) Create(ctx context.Context, medicine *model.Medicine) (*model.Medicine, error) {
	result, err := r.db.ExecContext(ctx, `
		INSERT INTO medicines (
			name, purpose, expiry_date, storage_location,
			quantity, notes, is_near_expiry, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`,
		medicine.Name,
		medicine.Purpose,
		medicine.ExpiryDate.Format(model.DateLayout),
		medicine.StorageLocation,
		medicine.Quantity,
		medicine.Notes,
		boolToInt(medicine.IsNearExpiry),
		medicine.CreatedAt.Format(time.RFC3339Nano),
		medicine.UpdatedAt.Format(time.RFC3339Nano),
	)
	if err != nil {
		return nil, fmt.Errorf("insert medicine: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("read inserted medicine id: %w", err)
	}

	medicine.ID = id
	return medicine, nil
}

func (r *SQLiteRepository) GetByID(ctx context.Context, id int64) (*model.Medicine, error) {
	row := r.db.QueryRowContext(ctx, "SELECT"+medicineColumns+" FROM medicines WHERE id = ?", id)
	medicine, err := scanMedicine(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, model.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return medicine, nil
}

func (r *SQLiteRepository) List(ctx context.Context, filter ListFilter) ([]model.Medicine, int64, error) {
	whereClause := ""
	args := make([]any, 0, 3)
	if filter.Location != "" {
		whereClause = " WHERE storage_location = ?"
		args = append(args, filter.Location)
	}

	var total int64
	countQuery := "SELECT COUNT(*) FROM medicines" + whereClause
	if err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count medicines: %w", err)
	}

	offset := (filter.Page - 1) * filter.PageSize
	listQuery := "SELECT" + medicineColumns + " FROM medicines" + whereClause +
		" ORDER BY expiry_date ASC, id ASC LIMIT ? OFFSET ?"
	listArgs := append(append([]any{}, args...), filter.PageSize, offset)

	rows, err := r.db.QueryContext(ctx, listQuery, listArgs...)
	if err != nil {
		return nil, 0, fmt.Errorf("list medicines: %w", err)
	}
	defer rows.Close()

	items := make([]model.Medicine, 0, filter.PageSize)
	for rows.Next() {
		medicine, err := scanMedicine(rows)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, *medicine)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate medicines: %w", err)
	}

	return items, total, nil
}

func (r *SQLiteRepository) Update(ctx context.Context, medicine *model.Medicine) (*model.Medicine, error) {
	result, err := r.db.ExecContext(ctx, `
		UPDATE medicines
		SET name = ?, purpose = ?, expiry_date = ?, storage_location = ?,
			quantity = ?, notes = ?, is_near_expiry = ?, updated_at = ?
		WHERE id = ?
	`,
		medicine.Name,
		medicine.Purpose,
		medicine.ExpiryDate.Format(model.DateLayout),
		medicine.StorageLocation,
		medicine.Quantity,
		medicine.Notes,
		boolToInt(medicine.IsNearExpiry),
		medicine.UpdatedAt.Format(time.RFC3339Nano),
		medicine.ID,
	)
	if err != nil {
		return nil, fmt.Errorf("update medicine: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return nil, fmt.Errorf("read updated medicine count: %w", err)
	}
	if affected == 0 {
		return nil, model.ErrNotFound
	}

	return medicine, nil
}

func (r *SQLiteRepository) Delete(ctx context.Context, id int64) error {
	result, err := r.db.ExecContext(ctx, "DELETE FROM medicines WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("delete medicine: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("read deleted medicine count: %w", err)
	}
	if affected == 0 {
		return model.ErrNotFound
	}

	return nil
}

func (r *SQLiteRepository) UpdateQuantity(ctx context.Context, id int64, quantity int) (*model.Medicine, error) {
	result, err := r.db.ExecContext(ctx, "UPDATE medicines SET quantity = ?, updated_at = ? WHERE id = ?",
		quantity,
		time.Now().UTC().Format(time.RFC3339Nano),
		id,
	)
	if err != nil {
		return nil, fmt.Errorf("update medicine quantity: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return nil, fmt.Errorf("read updated medicine count: %w", err)
	}
	if affected == 0 {
		return nil, model.ErrNotFound
	}

	return r.GetByID(ctx, id)
}

func (r *SQLiteRepository) AdjustQuantity(ctx context.Context, id int64, delta int) (*model.Medicine, error) {
	result, err := r.db.ExecContext(ctx,
		"UPDATE medicines SET quantity = quantity + ?, updated_at = ? WHERE id = ? AND quantity + ? >= 0",
		delta,
		time.Now().UTC().Format(time.RFC3339Nano),
		id,
		delta,
	)
	if err != nil {
		return nil, fmt.Errorf("adjust medicine quantity: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return nil, fmt.Errorf("read adjusted medicine count: %w", err)
	}
	if affected == 0 {
		var quantity int
		err := r.db.QueryRowContext(ctx, "SELECT quantity FROM medicines WHERE id = ?", id).Scan(&quantity)
		if errors.Is(err, sql.ErrNoRows) {
			return nil, model.ErrNotFound
		}
		if err != nil {
			return nil, fmt.Errorf("read medicine quantity: %w", err)
		}
		return nil, model.ErrInsufficientStock
	}

	return r.GetByID(ctx, id)
}

func (r *SQLiteRepository) MarkNearExpiry(ctx context.Context, id int64, nearExpiry bool) (*model.Medicine, error) {
	result, err := r.db.ExecContext(ctx, "UPDATE medicines SET is_near_expiry = ?, updated_at = ? WHERE id = ?",
		boolToInt(nearExpiry),
		time.Now().UTC().Format(time.RFC3339Nano),
		id,
	)
	if err != nil {
		return nil, fmt.Errorf("update medicine near expiry flag: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return nil, fmt.Errorf("read updated medicine count: %w", err)
	}
	if affected == 0 {
		return nil, model.ErrNotFound
	}

	return r.GetByID(ctx, id)
}

type scanner interface {
	Scan(dest ...any) error
}

func scanMedicine(row scanner) (*model.Medicine, error) {
	var medicine model.Medicine
	var expiryDate, createdAt, updatedAt string
	var nearExpiry int

	if err := row.Scan(
		&medicine.ID,
		&medicine.Name,
		&medicine.Purpose,
		&expiryDate,
		&medicine.StorageLocation,
		&medicine.Quantity,
		&medicine.Notes,
		&nearExpiry,
		&createdAt,
		&updatedAt,
	); err != nil {
		return nil, fmt.Errorf("scan medicine: %w", err)
	}

	parsedExpiry, err := time.Parse(model.DateLayout, expiryDate)
	if err != nil {
		return nil, fmt.Errorf("parse medicine expiry date: %w", err)
	}
	parsedCreatedAt, err := time.Parse(time.RFC3339Nano, createdAt)
	if err != nil {
		return nil, fmt.Errorf("parse medicine created time: %w", err)
	}
	parsedUpdatedAt, err := time.Parse(time.RFC3339Nano, updatedAt)
	if err != nil {
		return nil, fmt.Errorf("parse medicine updated time: %w", err)
	}

	medicine.ExpiryDate = parsedExpiry
	medicine.CreatedAt = parsedCreatedAt
	medicine.UpdatedAt = parsedUpdatedAt
	medicine.IsNearExpiry = nearExpiry != 0

	return &medicine, nil
}

func boolToInt(value bool) int {
	if value {
		return 1
	}
	return 0
}

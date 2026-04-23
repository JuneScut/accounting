package sqlite

import (
	"context"
	"database/sql"

	"accounting/apps/api/internal/domain"
)

type CategoryRepository struct {
	db *sql.DB
}

func NewCategoryRepository(db *sql.DB) *CategoryRepository {
	return &CategoryRepository{db: db}
}

func (r *CategoryRepository) List(ctx context.Context) ([]domain.Category, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, name, type, parent_id, sort_order, is_active
		FROM categories
		ORDER BY sort_order, id
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var categories []domain.Category
	for rows.Next() {
		var category domain.Category
		var parentID sql.NullInt64
		if err := rows.Scan(&category.ID, &category.Name, &category.Type, &parentID, &category.SortOrder, &category.IsActive); err != nil {
			return nil, err
		}
		if parentID.Valid {
			category.ParentID = &parentID.Int64
		}
		categories = append(categories, category)
	}

	return categories, rows.Err()
}

func (r *CategoryRepository) Create(ctx context.Context, category domain.Category) (domain.Category, error) {
	result, err := r.db.ExecContext(ctx, `
		INSERT INTO categories (name, type, parent_id, sort_order, is_active)
		VALUES (?, ?, ?, ?, ?)
	`, category.Name, category.Type, category.ParentID, category.SortOrder, category.IsActive)
	if err != nil {
		return domain.Category{}, err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return domain.Category{}, err
	}

	category.ID = id
	return category, nil
}

func (r *CategoryRepository) Update(ctx context.Context, id int64, category domain.Category) (domain.Category, error) {
	_, err := r.db.ExecContext(ctx, `
		UPDATE categories
		SET name = ?, type = ?, parent_id = ?, sort_order = ?, is_active = ?, updated_at = CURRENT_TIMESTAMP
		WHERE id = ?
	`, category.Name, category.Type, category.ParentID, category.SortOrder, category.IsActive, id)
	if err != nil {
		return domain.Category{}, err
	}

	category.ID = id
	return category, nil
}

func (r *CategoryRepository) FindByNameAndType(ctx context.Context, name string, categoryType string, parentID *int64) (domain.Category, error) {
	var category domain.Category
	var parent sql.NullInt64
	row := r.db.QueryRowContext(ctx, `
		SELECT id, name, type, parent_id, sort_order, is_active
		FROM categories
		WHERE name = ? AND type = ? AND (
			(parent_id IS NULL AND ? IS NULL) OR parent_id = ?
		)
		LIMIT 1
	`, name, categoryType, parentID, parentID)
	if err := row.Scan(&category.ID, &category.Name, &category.Type, &parent, &category.SortOrder, &category.IsActive); err != nil {
		return domain.Category{}, err
	}
	if parent.Valid {
		category.ParentID = &parent.Int64
	}
	return category, nil
}

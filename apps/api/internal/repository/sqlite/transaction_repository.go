package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"accounting/apps/api/internal/domain"
)

type TransactionRepository struct {
	db *sql.DB
}

func NewTransactionRepository(db *sql.DB) *TransactionRepository {
	return &TransactionRepository{db: db}
}

func (r *TransactionRepository) List(ctx context.Context, txType string) ([]domain.Transaction, error) {
	query := `
		SELECT id, amount, type, category_id, subcategory_id, occurred_at, note, merchant, source, status
		FROM transactions
	`
	var args []any
	query += ` WHERE status != 'reversed'`
	if txType != "" {
		query += ` AND type = ?`
		args = append(args, txType)
	}
	query += ` ORDER BY occurred_at DESC, id DESC`

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var transactions []domain.Transaction
	for rows.Next() {
		var tx domain.Transaction
		var subcategoryID sql.NullInt64
		var occurredAt string
		if err := rows.Scan(&tx.ID, &tx.Amount, &tx.Type, &tx.CategoryID, &subcategoryID, &occurredAt, &tx.Note, &tx.Merchant, &tx.Source, &tx.Status); err != nil {
			return nil, err
		}
		if subcategoryID.Valid {
			tx.SubcategoryID = &subcategoryID.Int64
		}
		tx.OccurredAt, err = time.Parse(time.RFC3339, occurredAt)
		if err != nil {
			return nil, err
		}
		transactions = append(transactions, tx)
	}

	return transactions, rows.Err()
}

func (r *TransactionRepository) Create(ctx context.Context, tx domain.Transaction) (domain.Transaction, error) {
	if tx.Status == "" {
		tx.Status = "confirmed"
	}
	result, err := r.db.ExecContext(ctx, `
		INSERT INTO transactions (amount, type, category_id, subcategory_id, occurred_at, note, merchant, source, status)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, tx.Amount, tx.Type, tx.CategoryID, tx.SubcategoryID, tx.OccurredAt.Format(time.RFC3339), tx.Note, tx.Merchant, tx.Source, tx.Status)
	if err != nil {
		return domain.Transaction{}, err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return domain.Transaction{}, err
	}

	tx.ID = id
	return tx, nil
}

func (r *TransactionRepository) Get(ctx context.Context, id int64) (domain.Transaction, error) {
	var tx domain.Transaction
	var subcategoryID sql.NullInt64
	var occurredAt string
	err := r.db.QueryRowContext(ctx, `
		SELECT id, amount, type, category_id, subcategory_id, occurred_at, note, merchant, source, status
		FROM transactions
		WHERE id = ?
	`, id).Scan(&tx.ID, &tx.Amount, &tx.Type, &tx.CategoryID, &subcategoryID, &occurredAt, &tx.Note, &tx.Merchant, &tx.Source, &tx.Status)
	if err != nil {
		return domain.Transaction{}, err
	}

	if subcategoryID.Valid {
		tx.SubcategoryID = &subcategoryID.Int64
	}
	tx.OccurredAt, err = time.Parse(time.RFC3339, occurredAt)
	if err != nil {
		return domain.Transaction{}, err
	}
	return tx, nil
}

func (r *TransactionRepository) Update(ctx context.Context, id int64, tx domain.Transaction) (domain.Transaction, error) {
	if tx.Status == "" {
		tx.Status = "confirmed"
	}
	_, err := r.db.ExecContext(ctx, `
		UPDATE transactions
		SET amount = ?, type = ?, category_id = ?, subcategory_id = ?, occurred_at = ?, note = ?, merchant = ?, source = ?, status = ?, updated_at = CURRENT_TIMESTAMP
		WHERE id = ?
	`, tx.Amount, tx.Type, tx.CategoryID, tx.SubcategoryID, tx.OccurredAt.Format(time.RFC3339), tx.Note, tx.Merchant, tx.Source, tx.Status, id)
	if err != nil {
		return domain.Transaction{}, err
	}

	tx.ID = id
	return tx, nil
}

func (r *TransactionRepository) Delete(ctx context.Context, id int64) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM transactions WHERE id = ?`, id)
	return err
}

func (r *TransactionRepository) SetStatus(ctx context.Context, id int64, status string) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE transactions
		SET status = ?, updated_at = CURRENT_TIMESTAMP
		WHERE id = ?
	`, status, id)
	return err
}

func (r *TransactionRepository) FindRefundMatch(ctx context.Context, amount float64, occurredAt time.Time, candidates ...string) (domain.Transaction, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, amount, type, category_id, subcategory_id, occurred_at, note, merchant, source, status
		FROM transactions
		WHERE type = 'expense' AND status = 'confirmed' AND amount = ? AND occurred_at <= ?
		ORDER BY occurred_at DESC, id DESC
	`, amount, occurredAt.Format(time.RFC3339))
	if err != nil {
		return domain.Transaction{}, err
	}
	defer rows.Close()

	for rows.Next() {
		tx, err := scanTransaction(rows)
		if err != nil {
			return domain.Transaction{}, err
		}
		normalizedMerchant := normalizeCompareText(tx.Merchant)
		normalizedNote := normalizeCompareText(tx.Note)
		for _, candidate := range candidates {
			normalizedCandidate := normalizeCompareText(candidate)
			if normalizedCandidate == "" {
				continue
			}
			if normalizedCandidate == normalizedMerchant || normalizedCandidate == normalizedNote ||
				strings.Contains(normalizedMerchant, normalizedCandidate) || strings.Contains(normalizedCandidate, normalizedMerchant) ||
				strings.Contains(normalizedNote, normalizedCandidate) || strings.Contains(normalizedCandidate, normalizedNote) {
				return tx, nil
			}
		}
	}

	if err := rows.Err(); err != nil {
		return domain.Transaction{}, err
	}

	return domain.Transaction{}, errors.New("refund match not found")
}

func NormalizeTypeFilter(raw string) string {
	return strings.TrimSpace(raw)
}

func scanTransaction(scanner interface{ Scan(dest ...any) error }) (domain.Transaction, error) {
	var tx domain.Transaction
	var subcategoryID sql.NullInt64
	var occurredAt string
	if err := scanner.Scan(&tx.ID, &tx.Amount, &tx.Type, &tx.CategoryID, &subcategoryID, &occurredAt, &tx.Note, &tx.Merchant, &tx.Source, &tx.Status); err != nil {
		return domain.Transaction{}, err
	}
	if subcategoryID.Valid {
		tx.SubcategoryID = &subcategoryID.Int64
	}
	parsedOccurredAt, err := time.Parse(time.RFC3339, occurredAt)
	if err != nil {
		return domain.Transaction{}, err
	}
	tx.OccurredAt = parsedOccurredAt
	return tx, nil
}

func normalizeCompareText(value string) string {
	replacer := strings.NewReplacer(" ", "", "\n", "", "\r", "", "\t", "", "（", "", "）", "", "(", "", ")", "", "-", "", "·", "", ",", "", ".", "")
	return replacer.Replace(strings.ToLower(strings.TrimSpace(value)))
}

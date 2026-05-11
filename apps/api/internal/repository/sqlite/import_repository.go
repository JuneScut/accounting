package sqlite

import (
	"context"
	"database/sql"
	"time"

	"accounting/apps/api/internal/domain"
)

type ImportRepository struct {
	db *sql.DB
}

func NewImportRepository(db *sql.DB) *ImportRepository {
	return &ImportRepository{db: db}
}

func (r *ImportRepository) CreateBatch(ctx context.Context, batch domain.ImportBatch) (domain.ImportBatch, error) {
	result, err := r.db.ExecContext(ctx, `
		INSERT INTO import_batches (
			user_id, file_name, bank, account_mask, period_start, period_end, status,
			imported_count, skipped_wealth_count, skipped_duplicate_count,
			skipped_unmapped_count, matched_refund_reversal_count, imported_unmatched_refund_count
		)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`,
		batch.UserID,
		batch.FileName,
		batch.Bank,
		batch.AccountMask,
		batch.PeriodStart,
		batch.PeriodEnd,
		batch.Status,
		batch.ImportedCount,
		batch.SkippedWealthCount,
		batch.SkippedDuplicateCount,
		batch.SkippedUnmappedCount,
		batch.MatchedRefundReversalCount,
		batch.ImportedUnmatchedRefundCount,
	)
	if err != nil {
		return domain.ImportBatch{}, err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return domain.ImportBatch{}, err
	}

	batch.ID = id
	return r.GetBatch(ctx, batch.UserID, id)
}

func (r *ImportRepository) UpdateBatch(ctx context.Context, batch domain.ImportBatch) error {
	result, err := r.db.ExecContext(ctx, `
		UPDATE import_batches
		SET status = ?, imported_count = ?, skipped_wealth_count = ?, skipped_duplicate_count = ?,
			skipped_unmapped_count = ?, matched_refund_reversal_count = ?, imported_unmatched_refund_count = ?
		WHERE id = ? AND user_id = ?
	`,
		batch.Status,
		batch.ImportedCount,
		batch.SkippedWealthCount,
		batch.SkippedDuplicateCount,
		batch.SkippedUnmappedCount,
		batch.MatchedRefundReversalCount,
		batch.ImportedUnmatchedRefundCount,
		batch.ID,
		batch.UserID,
	)
	if err != nil {
		return err
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (r *ImportRepository) CreateItem(ctx context.Context, item domain.ImportBatchItem) (domain.ImportBatchItem, error) {
	result, err := r.db.ExecContext(ctx, `
		INSERT INTO import_batch_items (
			batch_id, sequence, entry_date, amount, summary, counterparty, category_id, subcategory_id,
			fingerprint, status, reason, transaction_id, matched_transaction_id
		)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`,
		item.BatchID,
		item.Sequence,
		item.EntryDate,
		item.Amount,
		item.Summary,
		item.Counterparty,
		item.CategoryID,
		item.SubcategoryID,
		item.Fingerprint,
		item.Status,
		item.Reason,
		item.TransactionID,
		item.MatchedTransactionID,
	)
	if err != nil {
		return domain.ImportBatchItem{}, err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return domain.ImportBatchItem{}, err
	}
	item.ID = id
	return item, nil
}

func (r *ImportRepository) UpdateItem(ctx context.Context, item domain.ImportBatchItem) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE import_batch_items
		SET sequence = ?, entry_date = ?, amount = ?, summary = ?, counterparty = ?, category_id = ?, subcategory_id = ?,
			fingerprint = ?, status = ?, reason = ?, transaction_id = ?, matched_transaction_id = ?
		WHERE id = ? AND batch_id = ?
	`,
		item.Sequence,
		item.EntryDate,
		item.Amount,
		item.Summary,
		item.Counterparty,
		item.CategoryID,
		item.SubcategoryID,
		item.Fingerprint,
		item.Status,
		item.Reason,
		item.TransactionID,
		item.MatchedTransactionID,
		item.ID,
		item.BatchID,
	)
	return err
}

func (r *ImportRepository) DeleteItem(ctx context.Context, batchID int64, itemID int64) error {
	_, err := r.db.ExecContext(ctx, `
		DELETE FROM import_batch_items
		WHERE id = ? AND batch_id = ?
	`, itemID, batchID)
	return err
}

func (r *ImportRepository) DeleteBatch(ctx context.Context, userID int64, batchID int64) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx, `
		DELETE FROM import_batch_items
		WHERE batch_id IN (SELECT id FROM import_batches WHERE id = ? AND user_id = ?)
	`, batchID, userID); err != nil {
		return err
	}

	result, err := tx.ExecContext(ctx, `
		DELETE FROM import_batches
		WHERE id = ? AND user_id = ?
	`, batchID, userID)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return sql.ErrNoRows
	}

	return tx.Commit()
}

func (r *ImportRepository) ListBatches(ctx context.Context, userID int64) ([]domain.ImportBatch, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, user_id, file_name, bank, account_mask, period_start, period_end, status,
		       imported_count, skipped_wealth_count, skipped_duplicate_count,
		       skipped_unmapped_count, matched_refund_reversal_count,
		       imported_unmatched_refund_count, created_at
		FROM import_batches
		WHERE user_id = ?
		ORDER BY id DESC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var batches []domain.ImportBatch
	for rows.Next() {
		batch, err := scanImportBatch(rows)
		if err != nil {
			return nil, err
		}
		batches = append(batches, batch)
	}

	return batches, rows.Err()
}

func (r *ImportRepository) GetBatch(ctx context.Context, userID int64, id int64) (domain.ImportBatch, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT id, user_id, file_name, bank, account_mask, period_start, period_end, status,
		       imported_count, skipped_wealth_count, skipped_duplicate_count,
		       skipped_unmapped_count, matched_refund_reversal_count,
		       imported_unmatched_refund_count, created_at
		FROM import_batches
		WHERE id = ? AND user_id = ?
	`, id, userID)

	batch, err := scanImportBatch(row)
	if err != nil {
		return domain.ImportBatch{}, err
	}

	items, err := r.ListBatchItems(ctx, id)
	if err != nil {
		return domain.ImportBatch{}, err
	}
	batch.Items = items
	return batch, nil
}

func (r *ImportRepository) ListBatchItems(ctx context.Context, batchID int64) ([]domain.ImportBatchItem, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, batch_id, sequence, entry_date, amount, summary, counterparty, category_id, subcategory_id, fingerprint,
		       status, reason, transaction_id, matched_transaction_id, created_at
		FROM import_batch_items
		WHERE batch_id = ?
		ORDER BY sequence ASC, id ASC
	`, batchID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []domain.ImportBatchItem
	for rows.Next() {
		item, err := scanImportBatchItem(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}

	return items, rows.Err()
}

func (r *ImportRepository) FingerprintExists(ctx context.Context, userID int64, fingerprint string) (bool, error) {
	var count int
	err := r.db.QueryRowContext(ctx, `
		SELECT COUNT(1)
		FROM import_batch_items
		INNER JOIN import_batches ON import_batches.id = import_batch_items.batch_id
		WHERE import_batches.user_id = ?
		  AND import_batch_items.fingerprint = ?
		  AND import_batch_items.status IN ('imported', 'matched_refund_reversal', 'imported_unmatched_refund')
	`, userID, fingerprint).Scan(&count)
	return count > 0, err
}

type importBatchScanner interface {
	Scan(dest ...any) error
}

func scanImportBatch(scanner importBatchScanner) (domain.ImportBatch, error) {
	var batch domain.ImportBatch
	var createdAt string
	err := scanner.Scan(
		&batch.ID,
		&batch.UserID,
		&batch.FileName,
		&batch.Bank,
		&batch.AccountMask,
		&batch.PeriodStart,
		&batch.PeriodEnd,
		&batch.Status,
		&batch.ImportedCount,
		&batch.SkippedWealthCount,
		&batch.SkippedDuplicateCount,
		&batch.SkippedUnmappedCount,
		&batch.MatchedRefundReversalCount,
		&batch.ImportedUnmatchedRefundCount,
		&createdAt,
	)
	if err != nil {
		return domain.ImportBatch{}, err
	}
	batch.CreatedAt, err = time.Parse(time.RFC3339, normalizeTimestamp(createdAt))
	if err != nil {
		return domain.ImportBatch{}, err
	}
	return batch, nil
}

func scanImportBatchItem(scanner importBatchScanner) (domain.ImportBatchItem, error) {
	var item domain.ImportBatchItem
	var categoryID sql.NullInt64
	var subcategoryID sql.NullInt64
	var transactionID sql.NullInt64
	var matchedTransactionID sql.NullInt64
	var createdAt string
	err := scanner.Scan(
		&item.ID,
		&item.BatchID,
		&item.Sequence,
		&item.EntryDate,
		&item.Amount,
		&item.Summary,
		&item.Counterparty,
		&categoryID,
		&subcategoryID,
		&item.Fingerprint,
		&item.Status,
		&item.Reason,
		&transactionID,
		&matchedTransactionID,
		&createdAt,
	)
	if err != nil {
		return domain.ImportBatchItem{}, err
	}
	if categoryID.Valid {
		item.CategoryID = &categoryID.Int64
	}
	if subcategoryID.Valid {
		item.SubcategoryID = &subcategoryID.Int64
	}
	if transactionID.Valid {
		item.TransactionID = &transactionID.Int64
	}
	if matchedTransactionID.Valid {
		item.MatchedTransactionID = &matchedTransactionID.Int64
	}
	item.CreatedAt, err = time.Parse(time.RFC3339, normalizeTimestamp(createdAt))
	if err != nil {
		return domain.ImportBatchItem{}, err
	}
	return item, nil
}

func normalizeTimestamp(raw string) string {
	if len(raw) == len("2006-01-02 15:04:05") {
		return raw[:10] + "T" + raw[11:] + "Z"
	}
	return raw
}

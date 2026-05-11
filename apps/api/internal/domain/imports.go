package domain

import "time"

type ImportBatch struct {
	ID                           int64             `json:"id"`
	UserID                       int64             `json:"userId,omitempty"`
	FileName                     string            `json:"fileName"`
	Bank                         string            `json:"bank"`
	AccountMask                  string            `json:"accountMask"`
	PeriodStart                  string            `json:"periodStart"`
	PeriodEnd                    string            `json:"periodEnd"`
	Status                       string            `json:"status"`
	ImportedCount                int               `json:"importedCount"`
	SkippedWealthCount           int               `json:"skippedWealthCount"`
	SkippedDuplicateCount        int               `json:"skippedDuplicateCount"`
	SkippedUnmappedCount         int               `json:"skippedUnmappedCount"`
	MatchedRefundReversalCount   int               `json:"matchedRefundReversalCount"`
	ImportedUnmatchedRefundCount int               `json:"importedUnmatchedRefundCount"`
	CreatedAt                    time.Time         `json:"createdAt"`
	Items                        []ImportBatchItem `json:"items,omitempty"`
}

type ImportBatchItem struct {
	ID                   int64     `json:"id"`
	BatchID              int64     `json:"batchId"`
	Sequence             int       `json:"sequence"`
	EntryDate            string    `json:"entryDate"`
	Amount               float64   `json:"amount"`
	Summary              string    `json:"summary"`
	Counterparty         string    `json:"counterparty"`
	CategoryID           *int64    `json:"categoryId,omitempty"`
	SubcategoryID        *int64    `json:"subcategoryId,omitempty"`
	Fingerprint          string    `json:"-"`
	Status               string    `json:"status"`
	Reason               string    `json:"reason,omitempty"`
	TransactionID        *int64    `json:"transactionId,omitempty"`
	MatchedTransactionID *int64    `json:"matchedTransactionId,omitempty"`
	CreatedAt            time.Time `json:"createdAt"`
}

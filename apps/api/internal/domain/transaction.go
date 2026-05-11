package domain

import "time"

type Transaction struct {
	ID            int64     `json:"id"`
	UserID        int64     `json:"userId,omitempty"`
	Amount        float64   `json:"amount"`
	Type          string    `json:"type"`
	CategoryID    int64     `json:"categoryId"`
	SubcategoryID *int64    `json:"subcategoryId,omitempty"`
	OccurredAt    time.Time `json:"occurredAt"`
	Note          string    `json:"note"`
	Merchant      string    `json:"merchant"`
	Source        string    `json:"source"`
	Status        string    `json:"status"`
}

func (t Transaction) ValidType() bool {
	return t.Type == "expense" || t.Type == "income" || t.Type == "refund" || t.Type == "transfer"
}

func (t Transaction) ValidSource() bool {
	return t.Source == "manual" || t.Source == "pdf_import" || t.Source == "wechat_import"
}

func (t Transaction) ValidStatus() bool {
	return t.Status == "" || t.Status == "confirmed" || t.Status == "reversed"
}

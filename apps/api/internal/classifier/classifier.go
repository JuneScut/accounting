package classifier

import "context"

type Classifier interface {
	Classify(ctx context.Context, request Request) ([]Result, error)
}

type Request struct {
	Categories []CategoryCandidate `json:"categories"`
	Items      []Item              `json:"items"`
}

type CategoryCandidate struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	Type     string `json:"type"`
	ParentID *int64 `json:"parentId"`
}

type Item struct {
	ItemKey      string  `json:"itemKey"`
	Source       string  `json:"source"`
	Date         string  `json:"date"`
	Amount       float64 `json:"amount"`
	Summary      string  `json:"summary"`
	Counterparty string  `json:"counterparty"`
	Direction    string  `json:"direction"`
}

type Result struct {
	ItemKey       string  `json:"itemKey"`
	Type          string  `json:"type"`
	CategoryID    *int64  `json:"categoryId"`
	SubcategoryID *int64  `json:"subcategoryId"`
	Confidence    float64 `json:"confidence"`
	Reason        string  `json:"reason"`
}

type Target struct {
	CategoryID      int64
	SubcategoryID   *int64
	TransactionType string
}

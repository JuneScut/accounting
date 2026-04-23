package domain

type Category struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	Type      string `json:"type"`
	ParentID  *int64 `json:"parentId,omitempty"`
	SortOrder int    `json:"sortOrder"`
	IsActive  bool   `json:"isActive"`
}

func (c Category) ValidType() bool {
	return c.Type == "expense" || c.Type == "income" || c.Type == "refund" || c.Type == "transfer"
}

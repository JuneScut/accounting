package classifier

import (
	"testing"

	"accounting/apps/api/internal/domain"
)

func TestCategoryCandidatesIncludeOnlyActiveCategories(t *testing.T) {
	parentID := int64(1)
	categories := []domain.Category{
		{ID: 1, Name: "餐饮", Type: "expense", IsActive: true},
		{ID: 2, Name: "餐饮-咖啡", Type: "expense", ParentID: &parentID, IsActive: true},
		{ID: 3, Name: "停用", Type: "expense", IsActive: false},
	}

	candidates := CategoryCandidates(categories)

	if len(candidates) != 2 {
		t.Fatalf("expected 2 active candidates, got %d", len(candidates))
	}
	if candidates[0].ID != 1 || candidates[1].ID != 2 {
		t.Fatalf("expected active category ids [1 2], got %+v", candidates)
	}
}

func TestValidateResultAcceptsRootAndChildSelection(t *testing.T) {
	parentID := int64(1)
	categories := map[int64]domain.Category{
		1: {ID: 1, Name: "餐饮", Type: "expense", IsActive: true},
		2: {ID: 2, Name: "餐饮-咖啡", Type: "expense", ParentID: &parentID, IsActive: true},
	}
	result := Result{ItemKey: "item-1", Type: "expense", CategoryID: int64Ptr(1), SubcategoryID: int64Ptr(2), Confidence: 0.8}

	target, ok := ValidateResult(result, categories, 0.65)

	if !ok {
		t.Fatal("expected valid result")
	}
	if target.CategoryID != 1 || target.SubcategoryID == nil || *target.SubcategoryID != 2 || target.TransactionType != "expense" {
		t.Fatalf("unexpected target %+v", target)
	}
}

func TestValidateResultAcceptsRootOnlySelection(t *testing.T) {
	categories := map[int64]domain.Category{
		1: {ID: 1, Name: "购物", Type: "expense", IsActive: true},
	}
	result := Result{ItemKey: "item-1", Type: "expense", CategoryID: int64Ptr(1), Confidence: 0.9}

	target, ok := ValidateResult(result, categories, 0.65)

	if !ok {
		t.Fatal("expected valid root-only result")
	}
	if target.CategoryID != 1 || target.SubcategoryID != nil {
		t.Fatalf("unexpected target %+v", target)
	}
}

func TestValidateResultRejectsInvalidSelections(t *testing.T) {
	parentID := int64(1)
	otherParentID := int64(5)
	categories := map[int64]domain.Category{
		1: {ID: 1, Name: "餐饮", Type: "expense", IsActive: true},
		2: {ID: 2, Name: "餐饮-咖啡", Type: "expense", ParentID: &parentID, IsActive: true},
		3: {ID: 3, Name: "工资", Type: "income", IsActive: true},
		4: {ID: 4, Name: "停用", Type: "expense", IsActive: false},
		5: {ID: 5, Name: "购物", Type: "expense", IsActive: true},
		6: {ID: 6, Name: "购物-网购", Type: "expense", ParentID: &otherParentID, IsActive: true},
	}

	tests := []struct {
		name   string
		result Result
	}{
		{"low confidence", Result{Type: "expense", CategoryID: int64Ptr(1), Confidence: 0.64}},
		{"unknown type", Result{Type: "unknown", CategoryID: int64Ptr(1), Confidence: 0.9}},
		{"missing category", Result{Type: "expense", Confidence: 0.9}},
		{"inactive category", Result{Type: "expense", CategoryID: int64Ptr(4), Confidence: 0.9}},
		{"child as root", Result{Type: "expense", CategoryID: int64Ptr(2), Confidence: 0.9}},
		{"type mismatch", Result{Type: "expense", CategoryID: int64Ptr(3), Confidence: 0.9}},
		{"subcategory under different root", Result{Type: "expense", CategoryID: int64Ptr(1), SubcategoryID: int64Ptr(6), Confidence: 0.9}},
		{"subcategory missing", Result{Type: "expense", CategoryID: int64Ptr(1), SubcategoryID: int64Ptr(99), Confidence: 0.9}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, ok := ValidateResult(tt.result, categories, 0.65); ok {
				t.Fatalf("expected result to be rejected: %+v", tt.result)
			}
		})
	}
}

func int64Ptr(value int64) *int64 {
	return &value
}

package classifier

import "accounting/apps/api/internal/domain"

func CategoryCandidates(categories []domain.Category) []CategoryCandidate {
	candidates := make([]CategoryCandidate, 0, len(categories))
	for _, category := range categories {
		if !category.IsActive {
			continue
		}
		candidates = append(candidates, CategoryCandidate{
			ID:       category.ID,
			Name:     category.Name,
			Type:     category.Type,
			ParentID: category.ParentID,
		})
	}
	return candidates
}

func ValidateResult(result Result, categoriesByID map[int64]domain.Category, minConfidence float64) (Target, bool) {
	if result.Confidence < minConfidence || result.Type == "" || result.Type == "unknown" || result.CategoryID == nil {
		return Target{}, false
	}

	root, ok := categoriesByID[*result.CategoryID]
	if !ok || !root.IsActive || root.ParentID != nil || root.Type != result.Type {
		return Target{}, false
	}

	target := Target{
		CategoryID:      root.ID,
		TransactionType: root.Type,
	}
	if result.SubcategoryID == nil {
		return target, true
	}

	child, ok := categoriesByID[*result.SubcategoryID]
	if !ok || !child.IsActive || child.ParentID == nil || *child.ParentID != root.ID || child.Type != root.Type {
		return Target{}, false
	}

	target.SubcategoryID = &child.ID
	return target, true
}

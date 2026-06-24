package service

import (
	"context"
	"crypto/sha1"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"
	"time"

	"accounting/apps/api/internal/classifier"
	"accounting/apps/api/internal/domain"
	"accounting/apps/api/internal/importer/cmb"
	"accounting/apps/api/internal/importer/wechatxlsx"
	"accounting/apps/api/internal/repository/sqlite"
)

type ImportService struct {
	importRepo              *sqlite.ImportRepository
	transactionRepo         *sqlite.TransactionRepository
	categoryRepo            *sqlite.CategoryRepository
	classifier              classifier.Classifier
	classifierBatchSize     int
	classifierMinConfidence float64
}

func NewImportService(db *sql.DB) *ImportService {
	return NewImportServiceWithClassifier(db, nil, 20, 0.65)
}

func NewImportServiceWithClassifier(db *sql.DB, importClassifier classifier.Classifier, batchSize int, minConfidence float64) *ImportService {
	if batchSize <= 0 {
		batchSize = 20
	}
	if minConfidence <= 0 {
		minConfidence = 0.65
	}

	return &ImportService{
		importRepo:              sqlite.NewImportRepository(db),
		transactionRepo:         sqlite.NewTransactionRepository(db),
		categoryRepo:            sqlite.NewCategoryRepository(db),
		classifier:              importClassifier,
		classifierBatchSize:     batchSize,
		classifierMinConfidence: minConfidence,
	}
}

func (s *ImportService) ImportCMBPDF(ctx context.Context, userID int64, header *multipart.FileHeader, file multipart.File) (domain.ImportBatch, error) {
	if header == nil || file == nil {
		return domain.ImportBatch{}, errors.New("missing uploaded file")
	}
	if !strings.HasSuffix(strings.ToLower(header.Filename), ".pdf") {
		return domain.ImportBatch{}, errors.New("only pdf files are supported")
	}
	return s.ImportStatementFile(ctx, userID, header, file)
}

func (s *ImportService) ImportStatementFile(ctx context.Context, userID int64, header *multipart.FileHeader, file multipart.File) (domain.ImportBatch, error) {
	if header == nil || file == nil {
		return domain.ImportBatch{}, errors.New("missing uploaded file")
	}

	var (
		statement parsedImportStatement
		err       error
	)

	switch strings.ToLower(filepath.Ext(header.Filename)) {
	case ".pdf":
		statement, err = parseCMBUpload(file)
	case ".xlsx":
		statement, err = parseWeChatUpload(file)
	default:
		return domain.ImportBatch{}, errors.New("unsupported import file type")
	}
	if err != nil {
		return domain.ImportBatch{}, err
	}

	return s.importParsedStatement(ctx, userID, filepath.Base(header.Filename), statement)
}

func parseCMBUpload(file multipart.File) (parsedImportStatement, error) {
	tempFile, err := writeUploadToTemp(file, "cmb-statement-*.pdf")
	if err != nil {
		return parsedImportStatement{}, err
	}
	defer os.Remove(tempFile.Name())
	defer tempFile.Close()

	statement, err := cmb.ParseFile(tempFile.Name())
	if err != nil {
		return parsedImportStatement{}, err
	}

	items := make([]parsedImportItem, 0, len(statement.Items))
	for _, item := range statement.Items {
		items = append(items, parsedImportItem{
			Source:       "cmb",
			Sequence:     item.Sequence,
			Date:         item.Date,
			Amount:       item.Amount,
			Summary:      item.Summary,
			Counterparty: item.Counterparty,
		})
	}

	return parsedImportStatement{
		Bank:        statement.Bank,
		AccountMask: statement.AccountMask,
		PeriodStart: statement.PeriodStart,
		PeriodEnd:   statement.PeriodEnd,
		Items:       items,
	}, nil
}

func parseWeChatUpload(file multipart.File) (parsedImportStatement, error) {
	tempFile, err := writeUploadToTemp(file, "wechat-statement-*.xlsx")
	if err != nil {
		return parsedImportStatement{}, err
	}
	defer os.Remove(tempFile.Name())
	defer tempFile.Close()

	statement, err := wechatxlsx.ParseFile(tempFile.Name())
	if err != nil {
		return parsedImportStatement{}, err
	}

	items := make([]parsedImportItem, 0, len(statement.Items))
	for _, item := range statement.Items {
		items = append(items, parsedImportItem{
			Source:        "wechat",
			Sequence:      item.Sequence,
			Date:          item.Date,
			Amount:        item.Amount,
			Summary:       item.Type,
			Counterparty:  item.Counterparty,
			Direction:     item.Direction,
			TransactionID: item.TransactionID,
		})
	}

	return parsedImportStatement{
		Bank:        statement.Bank,
		PeriodStart: statement.PeriodStart,
		PeriodEnd:   statement.PeriodEnd,
		Items:       items,
	}, nil
}

func writeUploadToTemp(file multipart.File, pattern string) (*os.File, error) {
	tempFile, err := os.CreateTemp("", pattern)
	if err != nil {
		return nil, err
	}

	if _, err := file.Seek(0, 0); err == nil {
		// no-op, only for seekable uploads
	}
	if _, err := ioCopy(tempFile, file); err != nil {
		tempFile.Close()
		os.Remove(tempFile.Name())
		return nil, err
	}

	return tempFile, nil
}

func (s *ImportService) importParsedStatement(ctx context.Context, userID int64, fileName string, statement parsedImportStatement) (domain.ImportBatch, error) {
	categories, err := s.categoryRepo.List(ctx)
	if err != nil {
		return domain.ImportBatch{}, err
	}
	categoryLookup := buildImportCategoryLookup(categories)
	categoriesByID := buildCategoryIDLookup(categories)
	categoryCandidates := classifier.CategoryCandidates(categories)

	batch, err := s.importRepo.CreateBatch(ctx, domain.ImportBatch{
		UserID:      userID,
		FileName:    fileName,
		Bank:        statement.Bank,
		AccountMask: statement.AccountMask,
		PeriodStart: statement.PeriodStart,
		PeriodEnd:   statement.PeriodEnd,
		Status:      "draft",
	})
	if err != nil {
		return domain.ImportBatch{}, err
	}

	previewedItems := make([]domain.ImportBatchItem, 0, len(statement.Items))
	llmCandidates := make([]llmPreviewCandidate, 0)
	for _, item := range statement.Items {
		batchItem, _, needsLLM, err := s.previewStatementItemForImport(ctx, userID, batch.ID, item, categoryLookup)
		if err != nil {
			return domain.ImportBatch{}, err
		}
		if needsLLM && batchItem.Status == "skipped_unmapped" {
			llmCandidates = append(llmCandidates, llmPreviewCandidate{
				index: len(previewedItems),
				item:  item,
			})
		}
		previewedItems = append(previewedItems, batchItem)
	}

	s.applyLLMClassification(ctx, previewedItems, llmCandidates, categoryCandidates, categoriesByID)

	batch.Items = make([]domain.ImportBatchItem, 0, len(previewedItems))
	for _, batchItem := range previewedItems {
		createdItem, err := s.importRepo.CreateItem(ctx, batchItem)
		if err != nil {
			return domain.ImportBatch{}, err
		}
		batch.Items = append(batch.Items, createdItem)
	}

	summarizeBatchItems(&batch)
	if err := s.importRepo.UpdateBatch(ctx, batch); err != nil {
		return domain.ImportBatch{}, err
	}

	return s.importRepo.GetBatch(ctx, userID, batch.ID)
}

func (s *ImportService) ListBatches(ctx context.Context, userID int64) ([]domain.ImportBatch, error) {
	return s.importRepo.ListBatches(ctx, userID)
}

func (s *ImportService) GetBatch(ctx context.Context, userID int64, id int64) (domain.ImportBatch, error) {
	batch, err := s.importRepo.GetBatch(ctx, userID, id)
	if err != nil {
		return domain.ImportBatch{}, err
	}

	return s.normalizeDraftBatchSelections(ctx, userID, batch)
}

func (s *ImportService) DeleteBatch(ctx context.Context, userID int64, batchID int64) error {
	batch, err := s.GetBatch(ctx, userID, batchID)
	if err != nil {
		return err
	}
	if batch.Status != "draft" {
		return errors.New("only draft batches can be deleted")
	}

	return s.importRepo.DeleteBatch(ctx, userID, batchID)
}

func (s *ImportService) UpdateBatchItem(ctx context.Context, userID int64, batchID int64, itemID int64, input domain.ImportBatchItem) (domain.ImportBatch, error) {
	batch, err := s.GetBatch(ctx, userID, batchID)
	if err != nil {
		return domain.ImportBatch{}, err
	}
	if batch.Status != "draft" {
		return domain.ImportBatch{}, errors.New("only draft batches can be edited")
	}

	var target *domain.ImportBatchItem
	for index := range batch.Items {
		if batch.Items[index].ID == itemID {
			target = &batch.Items[index]
			break
		}
	}
	if target == nil {
		return domain.ImportBatch{}, sql.ErrNoRows
	}

	if input.EntryDate != "" {
		target.EntryDate = input.EntryDate
	}
	if input.Amount > 0 {
		target.Amount = input.Amount
	}
	if input.Summary != "" {
		target.Summary = input.Summary
	}
	if input.Counterparty != "" {
		target.Counterparty = input.Counterparty
	}
	if input.CategoryID != nil {
		target.CategoryID = input.CategoryID
		target.SubcategoryID = input.SubcategoryID

		categoriesByID, categoryErr := s.loadCategoryLookup(ctx)
		if categoryErr != nil {
			return domain.ImportBatch{}, categoryErr
		}
		if _, validateErr := resolveExplicitCategoryTarget(*target, categoriesByID); validateErr != nil {
			return domain.ImportBatch{}, validateErr
		}
	}

	if err := s.importRepo.UpdateItem(ctx, *target); err != nil {
		return domain.ImportBatch{}, err
	}

	return s.refreshDraftBatch(ctx, userID, batchID)
}

func (s *ImportService) DeleteBatchItem(ctx context.Context, userID int64, batchID int64, itemID int64) (domain.ImportBatch, error) {
	batch, err := s.GetBatch(ctx, userID, batchID)
	if err != nil {
		return domain.ImportBatch{}, err
	}
	if batch.Status != "draft" {
		return domain.ImportBatch{}, errors.New("only draft batches can be edited")
	}

	if err := s.importRepo.DeleteItem(ctx, batchID, itemID); err != nil {
		return domain.ImportBatch{}, err
	}

	return s.refreshDraftBatch(ctx, userID, batchID)
}

func (s *ImportService) CommitBatch(ctx context.Context, userID int64, batchID int64, itemIDs []int64) (domain.ImportBatch, error) {
	batch, err := s.GetBatch(ctx, userID, batchID)
	if err != nil {
		return domain.ImportBatch{}, err
	}
	if batch.Status != "draft" {
		return batch, nil
	}

	selectedIDs, err := normalizeSelectedItemIDs(batch.Items, itemIDs)
	if err != nil {
		return domain.ImportBatch{}, err
	}

	categoryLookup, err := s.loadImportCategories(ctx)
	if err != nil {
		return domain.ImportBatch{}, err
	}
	categoriesByID, err := s.loadCategoryLookup(ctx)
	if err != nil {
		return domain.ImportBatch{}, err
	}

	for index, item := range batch.Items {
		if selectedIDs != nil && !selectedIDs[item.ID] {
			continue
		}

		updatedItem, counters, itemErr := s.commitBatchItem(ctx, userID, batch.Bank, item, categoryLookup, categoriesByID)
		if itemErr != nil {
			return domain.ImportBatch{}, itemErr
		}
		if err := s.importRepo.UpdateItem(ctx, updatedItem); err != nil {
			return domain.ImportBatch{}, err
		}
		batch.Items[index] = updatedItem
		_ = counters
	}

	refreshedBatch, err := s.importRepo.GetBatch(ctx, userID, batchID)
	if err != nil {
		return domain.ImportBatch{}, err
	}

	summarizeBatchItems(&refreshedBatch)
	if hasPendingDraftItems(refreshedBatch.Items) {
		refreshedBatch.Status = "draft"
	} else {
		refreshedBatch.Status = "completed"
	}

	if err := s.importRepo.UpdateBatch(ctx, refreshedBatch); err != nil {
		return domain.ImportBatch{}, err
	}

	return s.importRepo.GetBatch(ctx, userID, batchID)
}

func normalizeSelectedItemIDs(items []domain.ImportBatchItem, itemIDs []int64) (map[int64]bool, error) {
	if itemIDs == nil {
		return nil, nil
	}
	if len(itemIDs) == 0 {
		return nil, errors.New("no import items selected")
	}

	allowed := make(map[int64]bool, len(items))
	for _, item := range items {
		allowed[item.ID] = true
	}

	selected := make(map[int64]bool, len(itemIDs))
	for _, id := range itemIDs {
		if !allowed[id] {
			return nil, errors.New("selected import items do not belong to batch")
		}
		selected[id] = true
	}

	return selected, nil
}

func hasPendingDraftItems(items []domain.ImportBatchItem) bool {
	for _, item := range items {
		switch item.Status {
		case "ready", "ready_refund", "skipped_unmapped":
			return true
		}
	}

	return false
}

func summarizeBatchItems(batch *domain.ImportBatch) {
	batch.ImportedCount = 0
	batch.SkippedWealthCount = 0
	batch.SkippedDuplicateCount = 0
	batch.SkippedUnmappedCount = 0
	batch.MatchedRefundReversalCount = 0
	batch.ImportedUnmatchedRefundCount = 0

	for _, item := range batch.Items {
		switch item.Status {
		case "imported":
			batch.ImportedCount++
		case "skipped_wealth":
			batch.SkippedWealthCount++
		case "skipped_duplicate":
			batch.SkippedDuplicateCount++
		case "skipped_unmapped":
			batch.SkippedUnmappedCount++
		case "matched_refund_reversal":
			batch.MatchedRefundReversalCount++
		case "imported_unmatched_refund":
			batch.ImportedUnmatchedRefundCount++
		}
	}
}

type importCounters struct {
	imported                int
	skippedWealth           int
	skippedDuplicate        int
	skippedUnmapped         int
	matchedRefundReversal   int
	importedUnmatchedRefund int
}

type categoryTargets struct {
	categoryID      int64
	subcategoryID   int64
	transactionType string
}

type parsedImportStatement struct {
	Bank        string
	AccountMask string
	PeriodStart string
	PeriodEnd   string
	Items       []parsedImportItem
}

type parsedImportItem struct {
	Source        string
	Sequence      int
	Date          string
	Amount        float64
	Summary       string
	Counterparty  string
	Direction     string
	TransactionID string
	Fingerprint   string
}

type llmPreviewCandidate struct {
	index int
	item  parsedImportItem
}

const (
	llmReasonUnavailable      = "llm category unavailable"
	llmReasonRequestFailed    = "llm category request failed"
	llmReasonInvalidResponse  = "llm category invalid response"
	llmReasonLowConfidence    = "llm category low confidence"
	llmReasonInvalidSelection = "llm category invalid selection"
)

func (s *ImportService) applyLLMClassification(
	ctx context.Context,
	items []domain.ImportBatchItem,
	candidates []llmPreviewCandidate,
	categoryCandidates []classifier.CategoryCandidate,
	categoriesByID map[int64]domain.Category,
) {
	if len(candidates) == 0 {
		return
	}
	if s.classifier == nil {
		markLLMCandidates(items, candidates, llmReasonUnavailable)
		return
	}

	for start := 0; start < len(candidates); start += s.classifierBatchSize {
		end := start + s.classifierBatchSize
		if end > len(candidates) {
			end = len(candidates)
		}
		s.applyLLMBatch(ctx, items, candidates[start:end], categoryCandidates, categoriesByID)
	}
}

func (s *ImportService) applyLLMBatch(
	ctx context.Context,
	items []domain.ImportBatchItem,
	candidates []llmPreviewCandidate,
	categoryCandidates []classifier.CategoryCandidate,
	categoriesByID map[int64]domain.Category,
) {
	requestItems := make([]classifier.Item, 0, len(candidates))
	candidatesByKey := make(map[string]llmPreviewCandidate, len(candidates))
	for _, candidate := range candidates {
		key := llmItemKey(candidate.item)
		candidatesByKey[key] = candidate
		requestItems = append(requestItems, classifier.Item{
			ItemKey:      key,
			Source:       candidate.item.Source,
			Date:         candidate.item.Date,
			Amount:       abs(candidate.item.Amount),
			Summary:      candidate.item.Summary,
			Counterparty: candidate.item.Counterparty,
			Direction:    candidate.item.Direction,
		})
	}

	results, err := s.classifier.Classify(ctx, classifier.Request{
		Categories: categoryCandidates,
		Items:      requestItems,
	})
	if err != nil {
		log.Printf("LLM classification failed: candidates=%d err=%v", len(candidates), err)
		markLLMCandidates(items, candidates, llmReasonRequestFailed)
		return
	}

	resultsByKey := make(map[string]classifier.Result, len(results))
	for _, result := range results {
		if _, ok := candidatesByKey[result.ItemKey]; !ok {
			markLLMCandidates(items, candidates, llmReasonInvalidResponse)
			return
		}
		if _, exists := resultsByKey[result.ItemKey]; exists {
			markLLMCandidates(items, candidates, llmReasonInvalidResponse)
			return
		}
		resultsByKey[result.ItemKey] = result
	}
	if len(resultsByKey) != len(candidates) {
		markLLMCandidates(items, candidates, llmReasonInvalidResponse)
		return
	}

	for _, candidate := range candidates {
		key := llmItemKey(candidate.item)
		result := resultsByKey[key]

		target, ok := classifier.ValidateResult(result, categoriesByID, s.classifierMinConfidence)
		if !ok {
			if result.Confidence < s.classifierMinConfidence {
				markLLMItem(&items[candidate.index], llmReasonLowConfidence)
				continue
			}
			markLLMItem(&items[candidate.index], llmReasonInvalidSelection)
			continue
		}

		applyClassifierTarget(&items[candidate.index], target)
	}
}

func markLLMCandidates(items []domain.ImportBatchItem, candidates []llmPreviewCandidate, reason string) {
	for _, candidate := range candidates {
		markLLMItem(&items[candidate.index], reason)
	}
}

func markLLMItem(item *domain.ImportBatchItem, reason string) {
	item.Status = "skipped_unmapped"
	item.Reason = reason
	item.CategoryID = nil
	item.SubcategoryID = nil
}

func applyClassifierTarget(item *domain.ImportBatchItem, target classifier.Target) {
	item.Status = "ready"
	item.Reason = ""
	item.CategoryID = int64Ptr(target.CategoryID)
	if target.SubcategoryID == nil {
		item.SubcategoryID = nil
		return
	}
	item.SubcategoryID = int64Ptr(*target.SubcategoryID)
}

func llmItemKey(item parsedImportItem) string {
	return fmt.Sprintf("%d", item.Sequence)
}

func (s *ImportService) previewStatementItem(ctx context.Context, userID int64, batchID int64, item parsedImportItem, categoryLookup map[string]domain.Category) (domain.ImportBatchItem, importCounters, error) {
	batchItem, counters, _, err := s.previewStatementItemForImport(ctx, userID, batchID, item, categoryLookup)
	return batchItem, counters, err
}

func (s *ImportService) previewStatementItemForImport(ctx context.Context, userID int64, batchID int64, item parsedImportItem, categoryLookup map[string]domain.Category) (domain.ImportBatchItem, importCounters, bool, error) {
	batchItem := domain.ImportBatchItem{
		BatchID:      batchID,
		Sequence:     item.Sequence,
		EntryDate:    item.Date,
		Amount:       abs(item.Amount),
		Summary:      item.Summary,
		Counterparty: item.Counterparty,
	}

	decision := resolveDefaultCategoryDecision(item, categoryLookup)
	previewedItem, counters, err := s.previewItemWithTarget(ctx, userID, batchItem, item, decision.target, decision.hasTarget, false)
	return previewedItem, counters, decision.needsLLM, err
}

func (s *ImportService) processRefundItem(ctx context.Context, userID int64, batchItem domain.ImportBatchItem, item parsedImportItem, target categoryTargets) (domain.ImportBatchItem, importCounters, error) {
	occurredAt, err := time.Parse(time.RFC3339, item.Date+"T00:00:00Z")
	if err != nil {
		return domain.ImportBatchItem{}, importCounters{}, err
	}

	match, err := s.transactionRepo.FindRefundMatch(ctx, userID, abs(item.Amount), occurredAt, item.Counterparty, item.Summary)
	if err == nil {
		if updateErr := s.transactionRepo.SetStatus(ctx, userID, match.ID, "reversed"); updateErr != nil {
			return domain.ImportBatchItem{}, importCounters{}, updateErr
		}
		batchItem.Status = "matched_refund_reversal"
		batchItem.MatchedTransactionID = &match.ID
		return batchItem, importCounters{matchedRefundReversal: 1}, nil
	}
	if err != nil && err.Error() != "refund match not found" {
		return domain.ImportBatchItem{}, importCounters{}, err
	}

	transactionID, createErr := s.createImportedTransaction(ctx, userID, item, target, "confirmed", "refund")
	if createErr != nil {
		return domain.ImportBatchItem{}, importCounters{}, createErr
	}
	batchItem.Status = "imported_unmatched_refund"
	batchItem.TransactionID = &transactionID
	return batchItem, importCounters{importedUnmatchedRefund: 1}, nil
}

func (s *ImportService) refreshDraftBatch(ctx context.Context, userID int64, batchID int64) (domain.ImportBatch, error) {
	batch, err := s.GetBatch(ctx, userID, batchID)
	if err != nil {
		return domain.ImportBatch{}, err
	}

	categoryLookup, err := s.loadImportCategories(ctx)
	if err != nil {
		return domain.ImportBatch{}, err
	}
	categoriesByID, err := s.loadCategoryLookup(ctx)
	if err != nil {
		return domain.ImportBatch{}, err
	}

	batch.Status = "draft"
	batch.ImportedCount = 0
	batch.SkippedWealthCount = 0
	batch.SkippedDuplicateCount = 0
	batch.SkippedUnmappedCount = 0
	batch.MatchedRefundReversalCount = 0
	batch.ImportedUnmatchedRefundCount = 0

	for _, existingItem := range batch.Items {
		item, counters, itemErr := s.previewBatchItem(ctx, userID, batch.Bank, existingItem, categoryLookup, categoriesByID)
		if itemErr != nil {
			return domain.ImportBatch{}, itemErr
		}
		if err := s.importRepo.UpdateItem(ctx, item); err != nil {
			return domain.ImportBatch{}, err
		}
		batch.SkippedWealthCount += counters.skippedWealth
		batch.SkippedDuplicateCount += counters.skippedDuplicate
		batch.SkippedUnmappedCount += counters.skippedUnmapped
	}

	if err := s.importRepo.UpdateBatch(ctx, batch); err != nil {
		return domain.ImportBatch{}, err
	}

	return s.importRepo.GetBatch(ctx, userID, batchID)
}

func (s *ImportService) normalizeDraftBatchSelections(ctx context.Context, userID int64, batch domain.ImportBatch) (domain.ImportBatch, error) {
	if batch.Status != "draft" || len(batch.Items) == 0 {
		return batch, nil
	}

	categoriesByID, err := s.loadCategoryLookup(ctx)
	if err != nil {
		return domain.ImportBatch{}, err
	}

	updated := false
	for index, item := range batch.Items {
		normalizedItem, changed := normalizeLegacyRootOnlyCategorySelection(item, categoriesByID)
		if !changed {
			continue
		}

		if err := s.importRepo.UpdateItem(ctx, normalizedItem); err != nil {
			return domain.ImportBatch{}, err
		}
		batch.Items[index] = normalizedItem
		updated = true
	}

	if !updated {
		return batch, nil
	}

	return s.importRepo.GetBatch(ctx, userID, batch.ID)
}

func normalizeLegacyRootOnlyCategorySelection(item domain.ImportBatchItem, categoriesByID map[int64]domain.Category) (domain.ImportBatchItem, bool) {
	if item.CategoryID == nil || item.SubcategoryID != nil {
		return item, false
	}

	category, ok := categoriesByID[*item.CategoryID]
	if !ok || category.ParentID == nil {
		return item, false
	}

	parent, ok := categoriesByID[*category.ParentID]
	if !ok || parent.ParentID != nil || parent.Type != category.Type {
		return item, false
	}

	item.CategoryID = int64Ptr(parent.ID)
	return item, true
}

func (s *ImportService) previewBatchItem(
	ctx context.Context,
	userID int64,
	bank string,
	item domain.ImportBatchItem,
	categoryLookup map[string]domain.Category,
	categoriesByID map[int64]domain.Category,
) (domain.ImportBatchItem, importCounters, error) {
	statementItem := parsedImportItem{
		Source:       bank,
		Sequence:     item.Sequence,
		Date:         item.EntryDate,
		Amount:       item.Amount,
		Summary:      item.Summary,
		Counterparty: item.Counterparty,
		Fingerprint:  item.Fingerprint,
	}

	target, ok, err := resolveSelectedCategoryTarget(statementItem, item, categoriesByID, categoryLookup)
	if err != nil {
		return domain.ImportBatchItem{}, importCounters{}, err
	}
	return s.previewItemWithTarget(ctx, userID, item, statementItem, target, ok, item.CategoryID != nil)
}

func (s *ImportService) commitBatchItem(
	ctx context.Context,
	userID int64,
	bank string,
	item domain.ImportBatchItem,
	categoryLookup map[string]domain.Category,
	categoriesByID map[int64]domain.Category,
) (domain.ImportBatchItem, importCounters, error) {
	statementItem := parsedImportItem{
		Source:       bank,
		Sequence:     item.Sequence,
		Date:         item.EntryDate,
		Amount:       item.Amount,
		Summary:      item.Summary,
		Counterparty: item.Counterparty,
		Fingerprint:  item.Fingerprint,
	}

	fingerprint := buildFingerprint(statementItem)
	item.Fingerprint = fingerprint
	item.Reason = ""
	item.TransactionID = nil
	item.MatchedTransactionID = nil

	target, ok, err := resolveSelectedCategoryTarget(statementItem, item, categoriesByID, categoryLookup)
	if err != nil {
		return domain.ImportBatchItem{}, importCounters{}, err
	}

	if item.CategoryID == nil && isWealthSummary(statementItem.Summary) {
		item.Status = "skipped_wealth"
		return item, importCounters{skippedWealth: 1}, nil
	}

	isDuplicate, err := s.importRepo.FingerprintExists(ctx, userID, fingerprint)
	if err != nil {
		return domain.ImportBatchItem{}, importCounters{}, err
	}
	if isDuplicate {
		item.Status = "skipped_duplicate"
		return item, importCounters{skippedDuplicate: 1}, nil
	}

	if !ok {
		item.Status = "skipped_unmapped"
		item.Reason = unmappedReason(statementItem.Summary)
		item.CategoryID = nil
		item.SubcategoryID = nil
		return item, importCounters{skippedUnmapped: 1}, nil
	}
	item.CategoryID = int64Ptr(target.categoryID)
	item.SubcategoryID = int64Ptr(target.subcategoryID)

	if target.transactionType == "refund" {
		processed, counters, refundErr := s.processRefundItem(ctx, userID, item, statementItem, target)
		if refundErr != nil {
			return domain.ImportBatchItem{}, importCounters{}, refundErr
		}
		processed.ID = item.ID
		processed.CreatedAt = item.CreatedAt
		return processed, counters, nil
	}

	transactionID, err := s.createImportedTransaction(ctx, userID, statementItem, target, "confirmed", target.transactionType)
	if err != nil {
		return domain.ImportBatchItem{}, importCounters{}, err
	}
	item.Status = "imported"
	item.TransactionID = &transactionID
	return item, importCounters{imported: 1}, nil
}

func (s *ImportService) createImportedTransaction(ctx context.Context, userID int64, item parsedImportItem, target categoryTargets, status string, txType string) (int64, error) {
	occurredAt, err := time.Parse(time.RFC3339, item.Date+"T00:00:00Z")
	if err != nil {
		return 0, err
	}

	source := "pdf_import"
	if item.Source == "wechat" {
		source = "wechat_import"
	}

	tx, err := s.transactionRepo.Create(ctx, domain.Transaction{
		UserID:        userID,
		Amount:        abs(item.Amount),
		Type:          txType,
		CategoryID:    target.categoryID,
		SubcategoryID: int64Ptr(target.subcategoryID),
		OccurredAt:    occurredAt,
		Note:          item.Summary,
		Merchant:      fallbackCounterparty(item.Counterparty, item.Summary),
		Source:        source,
		Status:        status,
	})
	if err != nil {
		return 0, err
	}
	return tx.ID, nil
}

func (s *ImportService) loadImportCategories(ctx context.Context) (map[string]domain.Category, error) {
	categories, err := s.categoryRepo.List(ctx)
	if err != nil {
		return nil, err
	}

	return buildImportCategoryLookup(categories), nil
}

func buildImportCategoryLookup(categories []domain.Category) map[string]domain.Category {
	lookup := make(map[string]domain.Category)
	for _, category := range categories {
		if !category.IsActive {
			continue
		}
		if category.ParentID == nil {
			lookup[importCategoryKey("root", category.Type, category.Name)] = category
			continue
		}
		lookup[importCategoryKey("child", category.Type, category.Name)] = category
	}
	return lookup
}

func importCategoryKey(kind string, categoryType string, name string) string {
	return fmt.Sprintf("%s:%s:%s", kind, categoryType, name)
}

func (s *ImportService) loadCategoryLookup(ctx context.Context) (map[int64]domain.Category, error) {
	categories, err := s.categoryRepo.List(ctx)
	if err != nil {
		return nil, err
	}

	return buildCategoryIDLookup(categories), nil
}

func buildCategoryIDLookup(categories []domain.Category) map[int64]domain.Category {
	lookup := make(map[int64]domain.Category, len(categories))
	for _, category := range categories {
		lookup[category.ID] = category
	}

	return lookup
}

func (s *ImportService) previewItemWithTarget(
	ctx context.Context,
	userID int64,
	batchItem domain.ImportBatchItem,
	statementItem parsedImportItem,
	target categoryTargets,
	hasTarget bool,
	hasExplicitCategory bool,
) (domain.ImportBatchItem, importCounters, error) {
	fingerprint := buildFingerprint(statementItem)
	batchItem.Fingerprint = fingerprint
	batchItem.Reason = ""
	batchItem.TransactionID = nil
	batchItem.MatchedTransactionID = nil

	if hasTarget {
		batchItem.CategoryID = int64Ptr(target.categoryID)
		batchItem.SubcategoryID = int64Ptr(target.subcategoryID)
	} else {
		batchItem.CategoryID = nil
		batchItem.SubcategoryID = nil
	}

	if !hasExplicitCategory && isWealthSummary(statementItem.Summary) {
		batchItem.Status = "skipped_wealth"
		return batchItem, importCounters{skippedWealth: 1}, nil
	}

	isDuplicate, err := s.importRepo.FingerprintExists(ctx, userID, fingerprint)
	if err != nil {
		return domain.ImportBatchItem{}, importCounters{}, err
	}
	if isDuplicate {
		batchItem.Status = "skipped_duplicate"
		return batchItem, importCounters{skippedDuplicate: 1}, nil
	}

	if !hasTarget {
		batchItem.Status = "skipped_unmapped"
		batchItem.Reason = unmappedReason(statementItem.Summary)
		return batchItem, importCounters{skippedUnmapped: 1}, nil
	}

	if target.transactionType == "refund" {
		batchItem.Status = "ready_refund"
		return batchItem, importCounters{}, nil
	}

	batchItem.Status = "ready"
	return batchItem, importCounters{}, nil
}

func resolveSelectedCategoryTarget(
	parsedItem parsedImportItem,
	item domain.ImportBatchItem,
	categoriesByID map[int64]domain.Category,
	categoryLookup map[string]domain.Category,
) (categoryTargets, bool, error) {
	if item.CategoryID == nil {
		decision := resolveDefaultCategoryDecision(parsedItem, categoryLookup)
		return decision.target, decision.hasTarget, nil
	}

	target, err := resolveExplicitCategoryTarget(item, categoriesByID)
	if err != nil {
		return categoryTargets{}, false, err
	}

	if fallback := resolveDefaultCategoryDecision(parsedItem, categoryLookup); fallback.hasTarget &&
		fallback.target.categoryID == target.categoryID &&
		fallback.target.subcategoryID == target.subcategoryID &&
		fallback.target.transactionType == "refund" {
		target.transactionType = "refund"
	}

	return target, true, nil
}

func resolveExplicitCategoryTarget(item domain.ImportBatchItem, categoriesByID map[int64]domain.Category) (categoryTargets, error) {
	if item.CategoryID == nil {
		return categoryTargets{}, errors.New("missing selected category")
	}

	root, ok := categoriesByID[*item.CategoryID]
	if !ok || !root.IsActive || root.ParentID != nil {
		return categoryTargets{}, errors.New("invalid selected category")
	}

	target := categoryTargets{
		categoryID:      root.ID,
		transactionType: root.Type,
	}

	if item.SubcategoryID == nil {
		return target, nil
	}

	child, ok := categoriesByID[*item.SubcategoryID]
	if !ok || !child.IsActive || child.ParentID == nil || *child.ParentID != root.ID || child.Type != root.Type {
		return categoryTargets{}, errors.New("invalid selected subcategory")
	}
	target.subcategoryID = child.ID
	return target, nil
}

type defaultCategoryDecision struct {
	target    categoryTargets
	hasTarget bool
	needsLLM  bool
}

func resolveDefaultCategoryDecision(item parsedImportItem, categoryLookup map[string]domain.Category) defaultCategoryDecision {
	switch item.Source {
	case "wechat":
		return resolveWeChatCategoryDecision(item, categoryLookup)
	default:
		return resolveCMBCategoryDecision(item, categoryLookup)
	}
}

func resolveCMBCategoryDecision(item parsedImportItem, categoryLookup map[string]domain.Category) defaultCategoryDecision {
	switch item.Summary {
	case "代发工资":
		return targetDecision(targetFromNames(categoryLookup, "income", "银行账单收入", "代发工资", "income"))
	case "汇入汇款":
		return targetDecision(targetFromNames(categoryLookup, "income", "银行账单收入", "汇入汇款", "income"))
	case "快捷退款", "退款":
		return targetDecision(targetFromNames(categoryLookup, "income", "银行账单收入", item.Summary, "refund"))
	case "账户结息":
		return targetDecision(targetFromNames(categoryLookup, "income", "银行账单收入", "账户结息", "income"))
	case "信用卡还款":
		return targetDecision(targetFromNames(categoryLookup, "transfer", "还款", "还款-信用卡", "transfer"))
	case "快捷支付", "消费", "一网通支付", "转账汇款":
		return defaultCategoryDecision{needsLLM: true}
	default:
		if cmb.IsCreditCardTransactionType(item.Summary) && !cmb.IsSupportedCreditCardTransactionType(item.Summary) {
			return defaultCategoryDecision{}
		}
		return defaultCategoryDecision{needsLLM: true}
	}
}

func resolveWeChatCategoryDecision(item parsedImportItem, categoryLookup map[string]domain.Category) defaultCategoryDecision {
	switch {
	case isWeChatRefundSummary(item.Summary):
		return targetDecision(targetFromNames(categoryLookup, "income", "银行账单收入", "退款", "refund"))
	case strings.Contains(item.Summary, "信用卡还款"):
		return targetDecision(targetFromNames(categoryLookup, "transfer", "还款", "还款-信用卡", "transfer"))
	case strings.Contains(item.Summary, "零钱通"):
		return targetDecision(targetFromNames(categoryLookup, "transfer", "账户互转", "账户互转-平台账户", "transfer"))
	case strings.Contains(item.Summary, "二维码收款"):
		return targetDecision(targetFromNames(categoryLookup, "income", "转账收入", "转账收入-收款到账", "income"))
	case strings.Contains(item.Summary, "转账") && item.Direction == "收入":
		return targetDecision(targetFromNames(categoryLookup, "income", "转账收入", "转账收入-他人转入", "income"))
	case strings.Contains(item.Summary, "群收款"):
		return targetDecision(targetFromNames(categoryLookup, "transfer", "收款", "收款-个人往来", "transfer"))
	case strings.Contains(item.Summary, "红包") && item.Direction == "收入":
		return targetDecision(targetFromNames(categoryLookup, "income", "红包", "红包-微信红包", "income"))
	case item.Direction == "中性交易":
		return targetDecision(targetFromNames(categoryLookup, "transfer", "账户互转", "", "transfer"))
	case item.Direction == "收入":
		return targetDecision(targetFromNames(categoryLookup, "income", "银行账单收入", "", "income"))
	case item.Direction == "支出":
		return defaultCategoryDecision{needsLLM: true}
	default:
		switch {
		case strings.Contains(item.Summary, "付款"):
			return defaultCategoryDecision{needsLLM: true}
		case strings.Contains(item.Summary, "收款"):
			return targetDecision(targetFromNames(categoryLookup, "income", "转账收入", "转账收入-收款到账", "income"))
		default:
			return defaultCategoryDecision{needsLLM: true}
		}
	}
}

func targetDecision(target categoryTargets, ok bool) defaultCategoryDecision {
	return defaultCategoryDecision{
		target:    target,
		hasTarget: ok,
	}
}

func targetFromNames(categoryLookup map[string]domain.Category, categoryType string, rootName string, childName string, transactionType string) (categoryTargets, bool) {
	root, ok := categoryLookup[importCategoryKey("root", categoryType, rootName)]
	if !ok {
		return categoryTargets{}, false
	}

	target := categoryTargets{
		categoryID:      root.ID,
		transactionType: transactionType,
	}
	if target.transactionType == "" {
		target.transactionType = categoryType
	}
	if childName == "" {
		return target, true
	}

	child, ok := categoryLookup[importCategoryKey("child", categoryType, childName)]
	if !ok {
		return categoryTargets{}, false
	}
	target.subcategoryID = child.ID
	return target, true
}

func buildFingerprint(item parsedImportItem) string {
	if item.Source == "wechat" {
		if strings.TrimSpace(item.TransactionID) != "" {
			sum := sha1.Sum([]byte("wechat:" + strings.TrimSpace(item.TransactionID)))
			return hex.EncodeToString(sum[:])
		}
		if item.Fingerprint != "" {
			return item.Fingerprint
		}
	}

	normalized := strings.Join([]string{
		item.Date,
		fmt.Sprintf("%.2f", item.Amount),
		normalizeText(item.Summary),
		normalizeText(item.Counterparty),
	}, "|")
	sum := sha1.Sum([]byte(normalized))
	return hex.EncodeToString(sum[:])
}

func isWeChatRefundSummary(summary string) bool {
	return strings.Contains(summary, "退款")
}

func isWealthSummary(summary string) bool {
	switch summary {
	case "朝朝宝转入", "朝朝宝转出待清算", "申购", "赎回":
		return true
	default:
		return false
	}
}

func normalizeText(value string) string {
	replacer := strings.NewReplacer(" ", "", "\n", "", "\r", "", "\t", "", "（", "", "）", "", "(", "", ")", "", "-", "", "·", "", ",", "", ".", "")
	return replacer.Replace(strings.ToLower(strings.TrimSpace(value)))
}

func fallbackCounterparty(counterparty string, summary string) string {
	if strings.TrimSpace(counterparty) != "" {
		return strings.TrimSpace(counterparty)
	}
	return strings.TrimSpace(summary)
}

func int64Ptr(value int64) *int64 {
	if value == 0 {
		return nil
	}
	return &value
}

func unmappedReason(summary string) string {
	if cmb.IsCreditCardTransactionType(summary) && !cmb.IsSupportedCreditCardTransactionType(summary) {
		return "暂不支持的信用卡交易类型：" + summary
	}
	return "no category mapping configured"
}

func abs(value float64) float64 {
	if value < 0 {
		return -value
	}
	return value
}

func ioCopy(dst *os.File, src multipart.File) (int64, error) {
	return dst.ReadFrom(src)
}

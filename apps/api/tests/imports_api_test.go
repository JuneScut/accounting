package tests

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"accounting/apps/api/internal/domain"
	"accounting/apps/api/internal/testutil"
)

func TestImportUploadAcceptsWechatXLSXAndCreatesDraftBatch(t *testing.T) {
	server := testutil.NewServer(t)
	defer server.Close()
	token := testutil.RegisterAndToken(t, server.URL)

	resp := testutil.PostMultipartFileWithToken(
		t,
		server.URL+"/api/imports/upload",
		"file",
		filepath.Join("..", "testdata", "wechat-pay-statement-sample.xlsx"),
		token,
	)
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("expected status %d, got %d, body=%s", http.StatusCreated, resp.StatusCode, testutil.Body(t, resp))
	}

	var batch importBatchResponse
	if err := json.NewDecoder(resp.Body).Decode(&batch); err != nil {
		t.Fatalf("decode batch response: %v", err)
	}

	if batch.Bank != "wechat" {
		t.Fatalf("expected bank wechat, got %q", batch.Bank)
	}
	if batch.Status != "draft" {
		t.Fatalf("expected draft batch, got %q", batch.Status)
	}
	if len(batch.Items) == 0 {
		t.Fatal("expected imported draft items")
	}

	hasSuggestedItem := false
	for _, item := range batch.Items {
		if item.Status == "ready" && item.CategoryID != nil {
			hasSuggestedItem = true
			break
		}
	}
	if !hasSuggestedItem {
		t.Fatal("expected at least one ready wechat item with a default category")
	}
}

func TestImportUploadRejectsUnsupportedExtensions(t *testing.T) {
	server := testutil.NewServer(t)
	defer server.Close()
	token := testutil.RegisterAndToken(t, server.URL)

	filePath := filepath.Join(t.TempDir(), "unsupported.txt")
	if err := os.WriteFile(filePath, []byte("not a statement"), 0o600); err != nil {
		t.Fatalf("write temp file: %v", err)
	}

	resp := testutil.PostMultipartFileWithToken(t, server.URL+"/api/imports/upload", "file", filePath, token)
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d, body=%s", http.StatusBadRequest, resp.StatusCode, testutil.Body(t, resp))
	}
}

type importBatchResponse struct {
	ID                           int64                `json:"id"`
	FileName                     string               `json:"fileName"`
	Bank                         string               `json:"bank"`
	AccountMask                  string               `json:"accountMask"`
	Status                       string               `json:"status"`
	ImportedCount                int                  `json:"importedCount"`
	SkippedWealthCount           int                  `json:"skippedWealthCount"`
	SkippedDuplicateCount        int                  `json:"skippedDuplicateCount"`
	SkippedUnmappedCount         int                  `json:"skippedUnmappedCount"`
	MatchedRefundReversalCount   int                  `json:"matchedRefundReversalCount"`
	ImportedUnmatchedRefundCount int                  `json:"importedUnmatchedRefundCount"`
	Items                        []importBatchItemDTO `json:"items"`
}

type importBatchItemDTO struct {
	ID                   int64   `json:"id"`
	EntryDate            string  `json:"entryDate"`
	Amount               float64 `json:"amount"`
	Status               string  `json:"status"`
	Summary              string  `json:"summary"`
	Counterparty         string  `json:"counterparty"`
	CategoryID           *int64  `json:"categoryId,omitempty"`
	SubcategoryID        *int64  `json:"subcategoryId,omitempty"`
	MatchedTransactionID *int64  `json:"matchedTransactionId,omitempty"`
	TransactionID        *int64  `json:"transactionId,omitempty"`
}

func TestImportPDFCreatesDraftAndCommitsTransactions(t *testing.T) {
	server := testutil.NewServer(t)
	defer server.Close()
	token := testutil.RegisterAndToken(t, server.URL)

	resp := testutil.PostMultipartFileWithToken(
		t,
		server.URL+"/api/imports/pdf",
		"file",
		filepath.Join("..", "testdata", "cmb-statement-sample.pdf"),
		token,
	)
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("expected status %d, got %d, body=%s", http.StatusCreated, resp.StatusCode, testutil.Body(t, resp))
	}

	var batch importBatchResponse
	if err := json.NewDecoder(resp.Body).Decode(&batch); err != nil {
		t.Fatalf("decode batch response: %v", err)
	}

	if batch.Bank != "cmb" {
		t.Fatalf("expected bank cmb, got %q", batch.Bank)
	}
	if batch.Status != "draft" {
		t.Fatalf("expected batch status draft, got %q", batch.Status)
	}
	if batch.ImportedCount != 0 {
		t.Fatalf("expected imported count 0 before commit, got %d", batch.ImportedCount)
	}
	if batch.SkippedWealthCount == 0 || len(batch.Items) == 0 {
		t.Fatal("expected wealth items to be skipped")
	}

	listResp := testutil.GetWithToken(t, server.URL+"/api/transactions", token)
	defer listResp.Body.Close()

	var transactions []domain.Transaction
	if err := json.NewDecoder(listResp.Body).Decode(&transactions); err != nil {
		t.Fatalf("decode transactions: %v", err)
	}

	if len(transactions) != 0 {
		t.Fatalf("expected 0 visible transactions before commit, got %d", len(transactions))
	}

	commitResp := testutil.PostJSONWithToken(t, server.URL+"/api/imports/"+int64String(batch.ID)+"/commit", "{}", token)
	defer commitResp.Body.Close()
	if commitResp.StatusCode != http.StatusOK {
		t.Fatalf("expected commit status %d, got %d, body=%s", http.StatusOK, commitResp.StatusCode, testutil.Body(t, commitResp))
	}

	var committedBatch importBatchResponse
	if err := json.NewDecoder(commitResp.Body).Decode(&committedBatch); err != nil {
		t.Fatalf("decode committed batch response: %v", err)
	}
	if committedBatch.Status != "draft" {
		t.Fatalf("expected committed batch status draft while LLM-unmapped items remain, got %q", committedBatch.Status)
	}
	if committedBatch.ImportedCount == 0 {
		t.Fatal("expected some deterministic items to import after commit")
	}
	if committedBatch.SkippedUnmappedCount == 0 {
		t.Fatal("expected ambiguous items to remain unmapped without DeepSeek classification")
	}

	postCommitListResp := testutil.GetWithToken(t, server.URL+"/api/transactions", token)
	defer postCommitListResp.Body.Close()

	if err := json.NewDecoder(postCommitListResp.Body).Decode(&transactions); err != nil {
		t.Fatalf("decode post-commit transactions: %v", err)
	}

	if len(transactions) == 0 {
		t.Fatal("expected visible transactions after deterministic commit")
	}
	for _, tx := range transactions {
		if tx.Note == "快捷支付" && tx.Merchant == "深圳市福田区莲花街道叶客八刀汤客" && tx.Amount == 25 {
			t.Fatal("expected refunded expense to be excluded from visible transactions")
		}
	}
}

func TestImportPDFKeepsAmbiguousItemsUnmappedWithoutDeepSeekKey(t *testing.T) {
	t.Setenv("DEEPSEEK_API_KEY", "")
	server := testutil.NewServer(t)
	defer server.Close()
	token := testutil.RegisterAndToken(t, server.URL)

	resp := testutil.PostMultipartFileWithToken(
		t,
		server.URL+"/api/imports/pdf",
		"file",
		filepath.Join("..", "testdata", "cmb-statement-sample.pdf"),
		token,
	)
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("expected status %d, got %d, body=%s", http.StatusCreated, resp.StatusCode, testutil.Body(t, resp))
	}

	var batch importBatchResponse
	if err := json.NewDecoder(resp.Body).Decode(&batch); err != nil {
		t.Fatalf("decode batch response: %v", err)
	}

	foundAmbiguous := false
	for _, item := range batch.Items {
		if item.Summary != "快捷支付" {
			continue
		}
		foundAmbiguous = true
		if item.Status != "skipped_unmapped" {
			t.Fatalf("expected ambiguous item skipped_unmapped without DeepSeek key, got %+v", item)
		}
		if item.CategoryID != nil || item.SubcategoryID != nil {
			t.Fatalf("expected no hardcoded or generic category fallback, got %+v", item)
		}
		break
	}
	if !foundAmbiguous {
		t.Fatal("expected at least one ambiguous 快捷支付 item in PDF sample")
	}
}

func TestImportCommitProcessesOnlySelectedItemIDs(t *testing.T) {
	server := testutil.NewServer(t)
	defer server.Close()
	token := testutil.RegisterAndToken(t, server.URL)

	resp := testutil.PostMultipartFileWithToken(
		t,
		server.URL+"/api/imports/pdf",
		"file",
		filepath.Join("..", "testdata", "cmb-statement-sample.pdf"),
		token,
	)
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("expected status %d, got %d, body=%s", http.StatusCreated, resp.StatusCode, testutil.Body(t, resp))
	}

	var batch importBatchResponse
	if err := json.NewDecoder(resp.Body).Decode(&batch); err != nil {
		t.Fatalf("decode batch response: %v", err)
	}

	var selectedID int64
	for _, item := range batch.Items {
		if item.Status == "ready" {
			selectedID = item.ID
			break
		}
	}
	if selectedID == 0 {
		t.Fatal("expected at least one ready item")
	}

	commitResp := testutil.PostJSONWithToken(
		t,
		server.URL+"/api/imports/"+int64String(batch.ID)+"/commit",
		`{"itemIds":[`+int64String(selectedID)+`]}`,
		token,
	)
	defer commitResp.Body.Close()

	if commitResp.StatusCode != http.StatusOK {
		t.Fatalf("expected commit status %d, got %d, body=%s", http.StatusOK, commitResp.StatusCode, testutil.Body(t, commitResp))
	}

	var committedBatch importBatchResponse
	if err := json.NewDecoder(commitResp.Body).Decode(&committedBatch); err != nil {
		t.Fatalf("decode committed batch response: %v", err)
	}
	if committedBatch.Status != "draft" {
		t.Fatalf("expected batch status draft after partial commit, got %q", committedBatch.Status)
	}
	if committedBatch.ImportedCount != 1 {
		t.Fatalf("expected imported count 1 after partial commit, got %d", committedBatch.ImportedCount)
	}

	importedCount := 0
	readyCount := 0
	for _, item := range committedBatch.Items {
		switch item.Status {
		case "imported":
			importedCount++
		case "ready", "ready_refund":
			readyCount++
		}
	}
	if importedCount != 1 {
		t.Fatalf("expected exactly one imported item after partial commit, got %d", importedCount)
	}
	if readyCount == 0 {
		t.Fatal("expected remaining ready items after partial commit")
	}
}

func TestImportCommitRejectsEmptyItemSelection(t *testing.T) {
	server := testutil.NewServer(t)
	defer server.Close()
	token := testutil.RegisterAndToken(t, server.URL)

	resp := testutil.PostMultipartFileWithToken(
		t,
		server.URL+"/api/imports/pdf",
		"file",
		filepath.Join("..", "testdata", "cmb-statement-sample.pdf"),
		token,
	)
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("expected status %d, got %d, body=%s", http.StatusCreated, resp.StatusCode, testutil.Body(t, resp))
	}

	var batch importBatchResponse
	if err := json.NewDecoder(resp.Body).Decode(&batch); err != nil {
		t.Fatalf("decode batch response: %v", err)
	}

	commitResp := testutil.PostJSONWithToken(
		t,
		server.URL+"/api/imports/"+int64String(batch.ID)+"/commit",
		`{"itemIds":[]}`,
		token,
	)
	defer commitResp.Body.Close()

	if commitResp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d, body=%s", http.StatusBadRequest, commitResp.StatusCode, testutil.Body(t, commitResp))
	}
}

func TestImportBatchItemCanBeEditedAndDeletedBeforeCommit(t *testing.T) {
	server := testutil.NewServer(t)
	defer server.Close()
	token := testutil.RegisterAndToken(t, server.URL)

	filePath := filepath.Join("..", "testdata", "cmb-statement-sample.pdf")
	resp := testutil.PostMultipartFileWithToken(t, server.URL+"/api/imports/pdf", "file", filePath, token)
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("expected draft upload status %d, got %d", http.StatusCreated, resp.StatusCode)
	}

	var batch importBatchResponse
	if err := json.NewDecoder(resp.Body).Decode(&batch); err != nil {
		t.Fatalf("decode draft batch response: %v", err)
	}

	if len(batch.Items) < 2 {
		t.Fatalf("expected at least 2 draft items, got %d", len(batch.Items))
	}

	expenseRoot, expenseChild := mustFindCategory(t, server.URL, "银行账单支出", "消费", "expense")
	targetItem := batch.Items[1]
	updatePayload := `{"entryDate":"2026-03-02","amount":26.5,"summary":"快捷支付","counterparty":"测试商户","categoryId":` + int64String(expenseRoot.ID) + `,"subcategoryId":` + int64String(expenseChild.ID) + `}`
	updateResp := testutil.PatchJSONWithToken(t, server.URL+"/api/imports/"+int64String(batch.ID)+"/items/"+int64String(targetItem.ID), updatePayload, token)
	defer updateResp.Body.Close()

	if updateResp.StatusCode != http.StatusOK {
		t.Fatalf("expected patch status %d, got %d, body=%s", http.StatusOK, updateResp.StatusCode, testutil.Body(t, updateResp))
	}

	var updatedBatch importBatchResponse
	if err := json.NewDecoder(updateResp.Body).Decode(&updatedBatch); err != nil {
		t.Fatalf("decode updated batch response: %v", err)
	}

	foundUpdated := false
	for _, item := range updatedBatch.Items {
		if item.ID == targetItem.ID {
			foundUpdated = true
			if item.EntryDate != "2026-03-02" || item.Amount != 26.5 || item.Counterparty != "测试商户" {
				t.Fatalf("expected item to be updated, got %+v", item)
			}
			if item.CategoryID == nil || *item.CategoryID != expenseRoot.ID {
				t.Fatalf("expected item category id %d, got %+v", expenseRoot.ID, item.CategoryID)
			}
			if item.SubcategoryID == nil || *item.SubcategoryID != expenseChild.ID {
				t.Fatalf("expected item subcategory id %d, got %+v", expenseChild.ID, item.SubcategoryID)
			}
		}
	}
	if !foundUpdated {
		t.Fatal("expected updated item to remain in batch")
	}

	deleteResp := deleteRequest(t, server.URL+"/api/imports/"+int64String(batch.ID)+"/items/"+int64String(updatedBatch.Items[0].ID), token)
	defer deleteResp.Body.Close()
	if deleteResp.StatusCode != http.StatusOK {
		t.Fatalf("expected delete status %d, got %d, body=%s", http.StatusOK, deleteResp.StatusCode, testutil.Body(t, deleteResp))
	}

	var prunedBatch importBatchResponse
	if err := json.NewDecoder(deleteResp.Body).Decode(&prunedBatch); err != nil {
		t.Fatalf("decode pruned batch response: %v", err)
	}
	if len(prunedBatch.Items) != len(updatedBatch.Items)-1 {
		t.Fatalf("expected deleted batch item count %d, got %d", len(updatedBatch.Items)-1, len(prunedBatch.Items))
	}
}

func TestDraftImportBatchCanBeDeleted(t *testing.T) {
	server := testutil.NewServer(t)
	defer server.Close()
	token := testutil.RegisterAndToken(t, server.URL)

	filePath := filepath.Join("..", "testdata", "cmb-statement-sample.pdf")
	resp := testutil.PostMultipartFileWithToken(t, server.URL+"/api/imports/pdf", "file", filePath, token)
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("expected draft upload status %d, got %d", http.StatusCreated, resp.StatusCode)
	}

	var batch importBatchResponse
	if err := json.NewDecoder(resp.Body).Decode(&batch); err != nil {
		t.Fatalf("decode draft batch response: %v", err)
	}

	deleteResp := deleteRequest(t, server.URL+"/api/imports/"+int64String(batch.ID), token)
	defer deleteResp.Body.Close()
	if deleteResp.StatusCode != http.StatusNoContent {
		t.Fatalf("expected delete status %d, got %d, body=%s", http.StatusNoContent, deleteResp.StatusCode, testutil.Body(t, deleteResp))
	}

	listResp := testutil.GetWithToken(t, server.URL+"/api/imports", token)
	defer listResp.Body.Close()

	var batches []importBatchResponse
	if err := json.NewDecoder(listResp.Body).Decode(&batches); err != nil {
		t.Fatalf("decode batches response: %v", err)
	}
	if len(batches) != 0 {
		t.Fatalf("expected no batches after deletion, got %d", len(batches))
	}

	getResp := testutil.GetWithToken(t, server.URL+"/api/imports/"+int64String(batch.ID), token)
	defer getResp.Body.Close()
	if getResp.StatusCode != http.StatusNotFound {
		t.Fatalf("expected get deleted batch status %d, got %d, body=%s", http.StatusNotFound, getResp.StatusCode, testutil.Body(t, getResp))
	}
}

func TestCompletedImportBatchCannotBeDeleted(t *testing.T) {
	server := testutil.NewServer(t)
	defer server.Close()
	token := testutil.RegisterAndToken(t, server.URL)

	filePath := filepath.Join("..", "testdata", "cmb-statement-sample.pdf")
	resp := testutil.PostMultipartFileWithToken(t, server.URL+"/api/imports/pdf", "file", filePath, token)
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("expected draft upload status %d, got %d", http.StatusCreated, resp.StatusCode)
	}

	var batch importBatchResponse
	if err := json.NewDecoder(resp.Body).Decode(&batch); err != nil {
		t.Fatalf("decode draft batch response: %v", err)
	}
	batch = categorizeUnmappedItemsAsBankExpense(t, server.URL, token, batch)

	commitResp := testutil.PostJSONWithToken(t, server.URL+"/api/imports/"+int64String(batch.ID)+"/commit", "{}", token)
	defer commitResp.Body.Close()
	if commitResp.StatusCode != http.StatusOK {
		t.Fatalf("expected commit status %d, got %d, body=%s", http.StatusOK, commitResp.StatusCode, testutil.Body(t, commitResp))
	}

	deleteResp := deleteRequest(t, server.URL+"/api/imports/"+int64String(batch.ID), token)
	defer deleteResp.Body.Close()
	if deleteResp.StatusCode != http.StatusConflict {
		t.Fatalf("expected delete status %d, got %d, body=%s", http.StatusConflict, deleteResp.StatusCode, testutil.Body(t, deleteResp))
	}

	getResp := testutil.GetWithToken(t, server.URL+"/api/imports/"+int64String(batch.ID), token)
	defer getResp.Body.Close()
	if getResp.StatusCode != http.StatusOK {
		t.Fatalf("expected completed batch to remain accessible, got %d", getResp.StatusCode)
	}
}

func TestImportBatchItemCategorySelectionAllowsRootOnlyCommit(t *testing.T) {
	server := testutil.NewServer(t)
	defer server.Close()
	token := testutil.RegisterAndToken(t, server.URL)

	filePath := filepath.Join("..", "testdata", "cmb-statement-sample.pdf")
	resp := testutil.PostMultipartFileWithToken(t, server.URL+"/api/imports/pdf", "file", filePath, token)
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("expected draft upload status %d, got %d", http.StatusCreated, resp.StatusCode)
	}

	var batch importBatchResponse
	if err := json.NewDecoder(resp.Body).Decode(&batch); err != nil {
		t.Fatalf("decode draft batch response: %v", err)
	}

	transferRoot, _ := mustFindCategory(t, server.URL, "还款", "", "transfer")
	targetItem := batch.Items[0]

	updatePayload := `{"categoryId":` + int64String(transferRoot.ID) + `}`
	updateResp := testutil.PatchJSONWithToken(t, server.URL+"/api/imports/"+int64String(batch.ID)+"/items/"+int64String(targetItem.ID), updatePayload, token)
	defer updateResp.Body.Close()

	if updateResp.StatusCode != http.StatusOK {
		t.Fatalf("expected patch status %d, got %d, body=%s", http.StatusOK, updateResp.StatusCode, testutil.Body(t, updateResp))
	}

	var updatedBatch importBatchResponse
	if err := json.NewDecoder(updateResp.Body).Decode(&updatedBatch); err != nil {
		t.Fatalf("decode updated batch response: %v", err)
	}

	for _, item := range updatedBatch.Items {
		if item.ID != targetItem.ID {
			continue
		}
		if item.Status != "ready" {
			t.Fatalf("expected root-selected item to become ready, got %q", item.Status)
		}
		if item.CategoryID == nil || *item.CategoryID != transferRoot.ID {
			t.Fatalf("expected item category id %d after selection, got %+v", transferRoot.ID, item.CategoryID)
		}
		if item.SubcategoryID != nil {
			t.Fatalf("expected no subcategory for root-only selection, got %+v", item.SubcategoryID)
		}
	}

	commitResp := testutil.PostJSONWithToken(t, server.URL+"/api/imports/"+int64String(batch.ID)+"/commit", "{}", token)
	defer commitResp.Body.Close()

	if commitResp.StatusCode != http.StatusOK {
		t.Fatalf("expected commit status %d, got %d, body=%s", http.StatusOK, commitResp.StatusCode, testutil.Body(t, commitResp))
	}

	listResp := testutil.GetWithToken(t, server.URL+"/api/transactions", token)
	defer listResp.Body.Close()

	var transactions []domain.Transaction
	if err := json.NewDecoder(listResp.Body).Decode(&transactions); err != nil {
		t.Fatalf("decode transactions after commit: %v", err)
	}

	foundCommitted := false
	for _, transaction := range transactions {
		if transaction.Note != targetItem.Summary {
			continue
		}
		if transaction.CategoryID != transferRoot.ID {
			continue
		}

		foundCommitted = true
		if transaction.SubcategoryID != nil {
			t.Fatalf("expected no subcategory on root-only imported transaction, got %+v", transaction.SubcategoryID)
		}
		if transaction.Type != "transfer" {
			t.Fatalf("expected transfer transaction type, got %q", transaction.Type)
		}
	}
	if !foundCommitted {
		t.Fatal("expected root-selected draft item to be committed as a transaction")
	}
}

func TestImportPDFSkipsDuplicatesOnSecondCommit(t *testing.T) {
	server := testutil.NewServer(t)
	defer server.Close()
	token := testutil.RegisterAndToken(t, server.URL)

	filePath := filepath.Join("..", "testdata", "cmb-statement-sample.pdf")
	firstResp := testutil.PostMultipartFileWithToken(t, server.URL+"/api/imports/pdf", "file", filePath, token)
	defer firstResp.Body.Close()

	if firstResp.StatusCode != http.StatusCreated {
		t.Fatalf("expected first upload status %d, got %d", http.StatusCreated, firstResp.StatusCode)
	}

	var firstBatch importBatchResponse
	if err := json.NewDecoder(firstResp.Body).Decode(&firstBatch); err != nil {
		t.Fatalf("decode first draft batch response: %v", err)
	}

	firstCommitResp := testutil.PostJSONWithToken(t, server.URL+"/api/imports/"+int64String(firstBatch.ID)+"/commit", "{}", token)
	defer firstCommitResp.Body.Close()
	if firstCommitResp.StatusCode != http.StatusOK {
		t.Fatalf("expected first commit status %d, got %d", http.StatusOK, firstCommitResp.StatusCode)
	}
	firstListResp := testutil.GetWithToken(t, server.URL+"/api/transactions", token)
	defer firstListResp.Body.Close()
	var firstTransactions []domain.Transaction
	if err := json.NewDecoder(firstListResp.Body).Decode(&firstTransactions); err != nil {
		t.Fatalf("decode transactions after first commit: %v", err)
	}
	if len(firstTransactions) == 0 {
		t.Fatal("expected visible transactions after first commit")
	}

	secondResp := testutil.PostMultipartFileWithToken(t, server.URL+"/api/imports/pdf", "file", filePath, token)
	defer secondResp.Body.Close()

	if secondResp.StatusCode != http.StatusCreated {
		t.Fatalf("expected second upload status %d, got %d", http.StatusCreated, secondResp.StatusCode)
	}

	var secondBatch importBatchResponse
	if err := json.NewDecoder(secondResp.Body).Decode(&secondBatch); err != nil {
		t.Fatalf("decode second batch response: %v", err)
	}

	secondCommitResp := testutil.PostJSONWithToken(t, server.URL+"/api/imports/"+int64String(secondBatch.ID)+"/commit", "{}", token)
	defer secondCommitResp.Body.Close()
	if secondCommitResp.StatusCode != http.StatusOK {
		t.Fatalf("expected second commit status %d, got %d", http.StatusOK, secondCommitResp.StatusCode)
	}

	var committedBatch importBatchResponse
	if err := json.NewDecoder(secondCommitResp.Body).Decode(&committedBatch); err != nil {
		t.Fatalf("decode second committed batch response: %v", err)
	}

	if committedBatch.SkippedDuplicateCount == 0 {
		t.Fatal("expected duplicate items to be skipped on second commit")
	}

	listResp := testutil.GetWithToken(t, server.URL+"/api/transactions", token)
	defer listResp.Body.Close()

	var transactions []domain.Transaction
	if err := json.NewDecoder(listResp.Body).Decode(&transactions); err != nil {
		t.Fatalf("decode transactions: %v", err)
	}

	if len(transactions) != len(firstTransactions) {
		t.Fatalf("expected visible transaction count to remain %d after duplicate upload, got %d", len(firstTransactions), len(transactions))
	}
}

func TestImportBatchesAreScopedToAuthenticatedUser(t *testing.T) {
	server := testutil.NewServer(t)
	defer server.Close()
	firstToken := testutil.RegisterAndTokenForEmail(t, server.URL, "import-first@example.com")
	secondToken := testutil.RegisterAndTokenForEmail(t, server.URL, "import-second@example.com")

	filePath := filepath.Join("..", "testdata", "cmb-statement-sample.pdf")
	resp := testutil.PostMultipartFileWithToken(t, server.URL+"/api/imports/pdf", "file", filePath, firstToken)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("expected draft upload status %d, got %d", http.StatusCreated, resp.StatusCode)
	}

	var batch importBatchResponse
	if err := json.NewDecoder(resp.Body).Decode(&batch); err != nil {
		t.Fatalf("decode draft batch response: %v", err)
	}

	firstListResp := testutil.GetWithToken(t, server.URL+"/api/imports", firstToken)
	defer firstListResp.Body.Close()
	var firstBatches []importBatchResponse
	if err := json.NewDecoder(firstListResp.Body).Decode(&firstBatches); err != nil {
		t.Fatalf("decode first user batches: %v", err)
	}
	if len(firstBatches) != 1 {
		t.Fatalf("expected first user to see 1 batch, got %d", len(firstBatches))
	}

	secondListResp := testutil.GetWithToken(t, server.URL+"/api/imports", secondToken)
	defer secondListResp.Body.Close()
	var secondBatches []importBatchResponse
	if err := json.NewDecoder(secondListResp.Body).Decode(&secondBatches); err != nil {
		t.Fatalf("decode second user batches: %v", err)
	}
	if len(secondBatches) != 0 {
		t.Fatalf("expected second user to see 0 batches, got %d", len(secondBatches))
	}

	crossUserGetResp := testutil.GetWithToken(t, server.URL+"/api/imports/"+int64String(batch.ID), secondToken)
	defer crossUserGetResp.Body.Close()
	if crossUserGetResp.StatusCode != http.StatusNotFound {
		t.Fatalf("expected cross-user batch lookup status %d, got %d", http.StatusNotFound, crossUserGetResp.StatusCode)
	}
}

func deleteRequest(t *testing.T, url string, token string) *http.Response {
	t.Helper()

	req, err := http.NewRequest(http.MethodDelete, url, nil)
	if err != nil {
		t.Fatalf("build delete request: %v", err)
	}
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("delete %s: %v", url, err)
	}

	return resp
}

func int64String(value int64) string {
	return strconv.FormatInt(value, 10)
}

func mustFindCategory(t *testing.T, serverURL string, rootName string, childName string, categoryType string) (domain.Category, domain.Category) {
	t.Helper()

	listResp := testutil.Get(t, serverURL+"/api/categories")
	defer listResp.Body.Close()

	var categories []domain.Category
	if err := json.NewDecoder(listResp.Body).Decode(&categories); err != nil {
		t.Fatalf("decode categories: %v", err)
	}

	var root domain.Category
	foundRoot := false
	for _, category := range categories {
		if category.Name == rootName && category.Type == categoryType && category.ParentID == nil {
			root = category
			foundRoot = true
			break
		}
	}
	if !foundRoot {
		t.Fatalf("expected root category %s/%s", categoryType, rootName)
	}
	if childName == "" {
		return root, domain.Category{}
	}

	for _, category := range categories {
		if category.Name == childName && category.Type == categoryType && category.ParentID != nil && *category.ParentID == root.ID {
			return root, category
		}
	}

	t.Fatalf("expected child category %s/%s under %s", categoryType, childName, rootName)
	return domain.Category{}, domain.Category{}
}

func categorizeUnmappedItemsAsBankExpense(t *testing.T, serverURL string, token string, batch importBatchResponse) importBatchResponse {
	t.Helper()

	expenseRoot, expenseChild := mustFindCategory(t, serverURL, "银行账单支出", "消费", "expense")
	updatedBatch := batch
	for _, item := range batch.Items {
		if item.Status != "skipped_unmapped" {
			continue
		}

		payload := `{"categoryId":` + int64String(expenseRoot.ID) + `,"subcategoryId":` + int64String(expenseChild.ID) + `}`
		resp := testutil.PatchJSONWithToken(t, serverURL+"/api/imports/"+int64String(batch.ID)+"/items/"+int64String(item.ID), payload, token)
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("expected patch status %d, got %d, body=%s", http.StatusOK, resp.StatusCode, testutil.Body(t, resp))
		}
		if err := json.NewDecoder(resp.Body).Decode(&updatedBatch); err != nil {
			t.Fatalf("decode updated batch response: %v", err)
		}
	}

	return updatedBatch
}

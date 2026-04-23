# Import Date Range Commit Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Let `/imports` filter parsed records by `entryDate` range and commit only the currently filtered ready items.

**Architecture:** Keep the date-range state in the web page, derive the filtered visible rows and the subset of committable item ids on the client, and send those ids to the existing commit endpoint. Extend the API commit handler and import service to accept an optional `itemIds` list, process only that subset, and keep the batch in `draft` until no actionable draft items remain.

**Tech Stack:** Go, SQLite, Next.js, React, Vitest, Testing Library

---

## File Structure

- Modify: `apps/api/internal/handler/imports.go`
- Modify: `apps/api/internal/service/import_service.go`
- Modify: `apps/api/tests/imports_api_test.go`
- Modify: `apps/web/lib/api.ts`
- Modify: `apps/web/components/imports/imports-page-client.tsx`
- Modify: `apps/web/tests/imports.test.tsx`

### Task 1: Add subset commit support in the API and service

**Files:**
- Modify: `apps/api/tests/imports_api_test.go`
- Modify: `apps/api/internal/handler/imports.go`
- Modify: `apps/api/internal/service/import_service.go`

- [ ] **Step 1: Write the failing API tests for subset commit and draft retention**

Add focused tests near the existing import commit coverage:

```go
func TestImportCommitProcessesOnlySelectedItemIDs(t *testing.T) {
	server := testutil.NewServer(t)
	defer server.Close()

	resp := testutil.PostMultipartFile(
		t,
		server.URL+"/api/imports/pdf",
		"file",
		filepath.Join("..", "testdata", "cmb-statement-sample.pdf"),
	)
	defer resp.Body.Close()

	var batch importBatchResponse
	if err := json.NewDecoder(resp.Body).Decode(&batch); err != nil {
		t.Fatalf("decode batch: %v", err)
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

	commitResp := testutil.PostJSON(
		t,
		server.URL+"/api/imports/"+int64String(batch.ID)+"/commit",
		`{"itemIds":[`+int64String(selectedID)+`]}`,
	)
	defer commitResp.Body.Close()

	if commitResp.StatusCode != http.StatusOK {
		t.Fatalf("expected commit status %d, got %d, body=%s", http.StatusOK, commitResp.StatusCode, testutil.Body(t, commitResp))
	}

	var committed importBatchResponse
	if err := json.NewDecoder(commitResp.Body).Decode(&committed); err != nil {
		t.Fatalf("decode committed batch: %v", err)
	}

	if committed.Status != "draft" {
		t.Fatalf("expected batch to stay draft after partial commit, got %q", committed.Status)
	}
	if committed.ImportedCount != 1 {
		t.Fatalf("expected one imported item, got %d", committed.ImportedCount)
	}
}

func TestImportCommitRejectsEmptyItemSelection(t *testing.T) {
	server := testutil.NewServer(t)
	defer server.Close()

	resp := testutil.PostMultipartFile(
		t,
		server.URL+"/api/imports/pdf",
		"file",
		filepath.Join("..", "testdata", "cmb-statement-sample.pdf"),
	)
	defer resp.Body.Close()

	var batch importBatchResponse
	if err := json.NewDecoder(resp.Body).Decode(&batch); err != nil {
		t.Fatalf("decode batch: %v", err)
	}

	commitResp := testutil.PostJSON(
		t,
		server.URL+"/api/imports/"+int64String(batch.ID)+"/commit",
		`{"itemIds":[]}`,
	)
	defer commitResp.Body.Close()

	if commitResp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d, body=%s", http.StatusBadRequest, commitResp.StatusCode, testutil.Body(t, commitResp))
	}
}
```

- [ ] **Step 2: Run the focused API tests and confirm they fail for the right reason**

Run:

```bash
cd /Users/ellilachen/githubProject/accounting/apps/api
go test ./tests -run 'TestImportCommitProcessesOnlySelectedItemIDs|TestImportCommitRejectsEmptyItemSelection' -count=1
```

Expected: FAIL because the handler ignores `itemIds`, `CommitBatch` always commits the whole batch, and empty selections are not rejected.

- [ ] **Step 3: Add commit request decoding in the handler**

Update `apps/api/internal/handler/imports.go` so `handleCommit` decodes an optional body like:

```go
type commitImportBatchRequest struct {
	ItemIDs []int64 `json:"itemIds"`
}
```

Pass the decoded selection into the service:

```go
var input commitImportBatchRequest
if r.ContentLength > 0 {
	if err := respond.Decode(r, &input); err != nil {
		respond.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
}

batch, err := h.service.CommitBatch(r.Context(), id, input.ItemIDs)
```

Return `400` for service-level validation errors such as:

```go
if err.Error() == "no import items selected" || err.Error() == "selected import items do not belong to batch" {
	status = http.StatusBadRequest
}
```

- [ ] **Step 4: Change the service to process only selected items and preserve draft status**

Refactor `apps/api/internal/service/import_service.go`:

```go
func (s *ImportService) CommitBatch(ctx context.Context, batchID int64, itemIDs []int64) (domain.ImportBatch, error) {
	batch, err := s.importRepo.GetBatch(ctx, batchID)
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

	// existing category lookup setup...

	for _, item := range batch.Items {
		if len(selectedIDs) > 0 && !selectedIDs[item.ID] {
			continue
		}
		updatedItem, counters, itemErr := s.commitBatchItem(ctx, batch.Bank, item, categoryLookup, categoriesByID)
		if itemErr != nil {
			return domain.ImportBatch{}, itemErr
		}
		if err := s.importRepo.UpdateItem(ctx, updatedItem); err != nil {
			return domain.ImportBatch{}, err
		}
		batch.ImportedCount += counters.imported
		batch.SkippedWealthCount += counters.skippedWealth
		batch.SkippedDuplicateCount += counters.skippedDuplicate
		batch.SkippedUnmappedCount += counters.skippedUnmapped
		batch.MatchedRefundReversalCount += counters.matchedRefundReversal
		batch.ImportedUnmatchedRefundCount += counters.importedUnmatchedRefund
	}

	refreshed, err := s.importRepo.GetBatch(ctx, batchID)
	if err != nil {
		return domain.ImportBatch{}, err
	}
	if hasPendingDraftItems(refreshed.Items) {
		refreshed.Status = "draft"
	} else {
		refreshed.Status = "completed"
	}
	if err := s.importRepo.UpdateBatch(ctx, refreshed); err != nil {
		return domain.ImportBatch{}, err
	}
	return s.importRepo.GetBatch(ctx, batchID)
}
```

Add helpers close to `CommitBatch`:

```go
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
```

- [ ] **Step 5: Run the focused API tests again and confirm they pass**

Run:

```bash
cd /Users/ellilachen/githubProject/accounting/apps/api
go test ./tests -run 'TestImportCommitProcessesOnlySelectedItemIDs|TestImportCommitRejectsEmptyItemSelection|TestImportPDFCreatesDraftAndCommitsTransactions' -count=1
```

Expected: PASS. The subset test stays `draft`, the empty selection test returns `400`, and the existing full-batch commit test still passes.

### Task 2: Add date-range filtering and filtered commit in the web page

**Files:**
- Modify: `apps/web/tests/imports.test.tsx`
- Modify: `apps/web/lib/api.ts`
- Modify: `apps/web/components/imports/imports-page-client.tsx`

- [ ] **Step 1: Write the failing web test for date-range filtering and filtered commit payload**

Add a new test to `apps/web/tests/imports.test.tsx` and tighten the existing commit assertion:

```tsx
it("filters draft items by date range and commits only filtered ready items", async () => {
  const user = userEvent.setup();
  render(await ImportsPage());

  await user.type(screen.getByLabelText("开始日期"), "2026-03-03");
  await user.type(screen.getByLabelText("结束日期"), "2026-03-04");

  expect(screen.queryByDisplayValue("陈丹燕")).not.toBeInTheDocument();
  expect(screen.getByDisplayValue("深圳市福田区莲花街道叶客八刀汤客")).toBeInTheDocument();
  expect(screen.getByDisplayValue("招银理财有限责任公司")).toBeInTheDocument();
  expect(screen.getByText("当前筛选范围内可提交 1 条")).toBeInTheDocument();

  await user.click(screen.getByRole("button", { name: "确认入库" }));

  await waitFor(() => {
    expect(fetchMock).toHaveBeenCalledWith(
      "http://127.0.0.1:8080/api/imports/1/commit",
      expect.objectContaining({
        method: "POST",
        body: JSON.stringify({ itemIds: [2] }),
      }),
    );
  });
});
```

Update the current commit test to assert the unfiltered default payload:

```tsx
expect(JSON.parse(String(commitCall?.[1]?.body))).toEqual({ itemIds: [1] })
```

Use the existing fixture statuses: item `1` is `ready`, item `2` is `ready_refund`, item `3` is `skipped_wealth`, item `4` is `skipped_unmapped`.

- [ ] **Step 2: Run the focused web test and confirm it fails**

Run:

```bash
cd /Users/ellilachen/githubProject/accounting/apps/web
npm test -- --run tests/imports.test.tsx
```

Expected: FAIL because there are no date inputs, no filtered counts, and commit still sends `{}`.

- [ ] **Step 3: Extend the API client commit helper to send selected ids**

Update `apps/web/lib/api.ts`:

```ts
export function commitImportBatchRequest(batchId: number, itemIds?: number[]) {
  return requestJson<ApiImportBatch>(`/api/imports/${batchId}/commit`, {
    method: "POST",
    headers: {
      "Content-Type": "application/json",
    },
    body: JSON.stringify(itemIds ? { itemIds } : {}),
  });
}
```

Keep the optional argument so other callers can still commit the whole batch by omission.

- [ ] **Step 4: Add date-range state, filtered rows, and filtered commit payload**

Update `apps/web/components/imports/imports-page-client.tsx` with page-local filter state:

```tsx
const [filterStartDate, setFilterStartDate] = React.useState("");
const [filterEndDate, setFilterEndDate] = React.useState("");
```

Add filter derivations near `pendingItems`:

```tsx
const hasInvalidDateRange =
  filterStartDate !== "" && filterEndDate !== "" && filterStartDate > filterEndDate;

const visibleItems = React.useMemo(() => {
  return (selectedBatch?.items ?? []).filter((item) => {
    if (filterStartDate !== "" && item.entryDate < filterStartDate) {
      return false;
    }
    if (filterEndDate !== "" && item.entryDate > filterEndDate) {
      return false;
    }
    return true;
  });
}, [filterEndDate, filterStartDate, selectedBatch]);

const pendingVisibleItems = React.useMemo(
  () => visibleItems.filter((item) => item.status === "ready" || item.status === "ready_refund"),
  [visibleItems],
);
```

Render the two date fields above the draft table:

```tsx
<div className="imports-draft-filters">
  <label>
    开始日期
    <input
      aria-label="开始日期"
      type="date"
      value={filterStartDate}
      onChange={(event) => setFilterStartDate(event.target.value)}
    />
  </label>
  <label>
    结束日期
    <input
      aria-label="结束日期"
      type="date"
      value={filterEndDate}
      onChange={(event) => setFilterEndDate(event.target.value)}
    />
  </label>
</div>
```

Use the filtered data in the toolbar and row rendering:

```tsx
<span>当前筛选范围内可提交 {pendingVisibleItems.length} 条</span>
```

and replace `(selectedBatch.items ?? []).map(...)` with `visibleItems.map(...)`.

Change commit to use only filtered ready ids and guard invalid/empty selection:

```tsx
const committableItemIds = pendingVisibleItems.map((item) => item.id);

if (hasInvalidDateRange) {
  setError("开始日期不能晚于结束日期");
  return;
}
if (committableItemIds.length === 0) {
  setError("当前筛选范围内没有可入库记录");
  return;
}

const nextBatch = await commitImportBatchRequest(selectedBatch.id, committableItemIds);
```

Disable the button when there is no current filtered selection:

```tsx
disabled={isCommitting || hasInvalidDateRange || pendingVisibleItems.length === 0}
```

- [ ] **Step 5: Run the focused web test again and confirm it passes**

Run:

```bash
cd /Users/ellilachen/githubProject/accounting/apps/web
npm test -- --run tests/imports.test.tsx
```

Expected: PASS. The page filters rows by date range, shows the filtered committable count, and posts only the visible ready item ids.

### Task 3: Fresh verification of the end-to-end behavior

**Files:**
- Modify: `apps/api/tests/imports_api_test.go`
- Modify: `apps/web/tests/imports.test.tsx`

- [ ] **Step 1: Run API verification for subset commit and legacy full commit**

Run:

```bash
cd /Users/ellilachen/githubProject/accounting/apps/api
go test ./tests -run 'TestImportCommitProcessesOnlySelectedItemIDs|TestImportCommitRejectsEmptyItemSelection|TestImportPDFCreatesDraftAndCommitsTransactions|TestImportBatchItemCategorySelectionAllowsRootOnlyCommit' -count=1
```

Expected: PASS. Partial commit works, empty selection is rejected, full commit compatibility stays intact, and root-only category commit still works.

- [ ] **Step 2: Run web verification for upload, edit, date filter, and filtered commit**

Run:

```bash
cd /Users/ellilachen/githubProject/accounting/apps/web
npm test -- --run tests/imports.test.tsx
```

Expected: PASS. The imports page still uploads, edits, deletes, and now filters plus commits by date range.

- [ ] **Step 3: Review behavior against the spec before closing**

Check these points explicitly:

```text
- /imports has start and end date inputs
- visible rows follow the current closed date range
- commit submits only filtered ready/ready_refund item ids
- partial commit leaves the batch in draft when actionable items remain
- full commit without itemIds still works
```

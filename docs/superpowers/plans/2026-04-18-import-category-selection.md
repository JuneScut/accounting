# Import Category Selection Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Let imported draft items on `/imports` carry a user-selected category so they can be saved and committed using either a root category alone or a root plus subcategory.

**Architecture:** Extend import draft items with `categoryId` and optional `subcategoryId`, keep existing summary-based mapping as a default suggestion source, and make commit use the draft's selected category when present. The web page loads categories with the batch detail, renders a single grouped selector per draft row, and persists the selected target through the existing item patch endpoint.

**Tech Stack:** Go, SQLite, Next.js, React, Vitest, Testing Library

---

### Task 1: API category fields on import draft items

**Files:**
- Modify: `apps/api/tests/imports_api_test.go`
- Modify: `apps/api/internal/domain/imports.go`
- Modify: `apps/api/internal/repository/sqlite/migrations.go`
- Modify: `apps/api/internal/repository/sqlite/import_repository.go`
- Modify: `apps/api/internal/service/import_service.go`

- [ ] **Step 1: Write the failing API tests**
- [ ] **Step 2: Run `go test ./tests -run TestImportBatchItemCanBeEditedAndDeletedBeforeCommit` in `apps/api` and confirm it fails**
- [ ] **Step 3: Add `categoryId` and `subcategoryId` storage and default suggestion behavior**
- [ ] **Step 4: Run the focused API tests again and confirm they pass**

### Task 2: Web category selector on imports page

**Files:**
- Modify: `apps/web/tests/imports.test.tsx`
- Modify: `apps/web/app/imports/page.tsx`
- Modify: `apps/web/lib/api.ts`
- Modify: `apps/web/components/imports/imports-page-client.tsx`

- [ ] **Step 1: Write the failing web test for category selection and save payload**
- [ ] **Step 2: Run `npm test -- --run tests/imports.test.tsx` in `apps/web` and confirm it fails**
- [ ] **Step 3: Load categories, render the selector, and submit selected ids**
- [ ] **Step 4: Run the focused web test again and confirm it passes**

### Task 3: End-to-end verification

**Files:**
- Modify: `apps/api/tests/imports_api_test.go`
- Modify: `apps/web/tests/imports.test.tsx`

- [ ] **Step 1: Run focused API verification**
- [ ] **Step 2: Run focused web verification**
- [ ] **Step 3: Review changed behavior against requirements: root-only category allowed, user can override parsed category, save payload includes selection**

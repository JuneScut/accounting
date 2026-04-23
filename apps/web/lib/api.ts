import type { ManualEntryMode, ManualEntrySubmitPayload } from "./types";

export type ApiCategory = {
  id: number;
  name: string;
  type: ManualEntryMode | "refund";
  parentId?: number;
  sortOrder: number;
  isActive: boolean;
};

export type ApiTransaction = {
  id: number;
  amount: number;
  type: ManualEntryMode | "refund";
  categoryId: number;
  subcategoryId?: number;
  occurredAt: string;
  note: string;
  merchant: string;
  source: string;
  status: string;
};

export type ApiImportBatchItem = {
  id: number;
  batchId: number;
  sequence: number;
  entryDate: string;
  amount: number;
  summary: string;
  counterparty: string;
  categoryId?: number;
  subcategoryId?: number;
  status: string;
  reason?: string;
  transactionId?: number;
  matchedTransactionId?: number;
};

export type ApiImportBatch = {
  id: number;
  fileName: string;
  bank: string;
  accountMask: string;
  periodStart: string;
  periodEnd: string;
  status: string;
  importedCount: number;
  skippedWealthCount: number;
  skippedDuplicateCount: number;
  skippedUnmappedCount: number;
  matchedRefundReversalCount: number;
  importedUnmatchedRefundCount: number;
  createdAt: string;
  items?: ApiImportBatchItem[];
};

const DEFAULT_API_BASE_URL = "http://127.0.0.1:8080";

function getApiBaseUrl() {
  return (
    process.env.NEXT_PUBLIC_ACCOUNTING_API_BASE_URL ??
    process.env.ACCOUNTING_API_BASE_URL ??
    DEFAULT_API_BASE_URL
  );
}

function buildApiUrl(path: string) {
  return `${getApiBaseUrl()}${path}`;
}

async function requestJson<T>(path: string, init?: RequestInit): Promise<T> {
  const response = await fetch(buildApiUrl(path), init);
  if (!response.ok) {
    throw new Error(`API request failed: ${response.status} ${response.statusText}`);
  }

  return (await response.json()) as T;
}

export function getCategoriesRequest() {
  return requestJson<ApiCategory[]>("/api/categories", {
    cache: "no-store",
  });
}

export function getTransactionsRequest() {
  return requestJson<ApiTransaction[]>("/api/transactions", {
    cache: "no-store",
  });
}

export function createTransactionRequest(payload: ManualEntrySubmitPayload) {
  return requestJson<ApiTransaction>("/api/transactions", {
    method: "POST",
    headers: {
      "Content-Type": "application/json",
    },
    body: JSON.stringify({
      amount: payload.amount,
      type: payload.type,
      categoryId: payload.categoryId,
      subcategoryId: payload.subcategoryId,
      occurredAt: payload.occurredAt,
      note: payload.note,
      merchant: payload.merchant,
      source: payload.source,
    }),
  });
}

export function getImportBatchesRequest() {
  return requestJson<ApiImportBatch[]>("/api/imports", {
    cache: "no-store",
  });
}

export function getImportBatchRequest(id: number) {
  return requestJson<ApiImportBatch>(`/api/imports/${id}`, {
    cache: "no-store",
  });
}

export async function uploadImportFileRequest(file: File) {
  const formData = new FormData();
  formData.append("file", file);

  const response = await fetch(buildApiUrl("/api/imports/upload"), {
    method: "POST",
    body: formData,
  });

  if (!response.ok) {
    throw new Error(`API request failed: ${response.status} ${response.statusText}`);
  }

  return (await response.json()) as ApiImportBatch;
}

export const uploadImportPDFRequest = uploadImportFileRequest;

export function updateImportBatchItemRequest(
  batchId: number,
  itemId: number,
  payload: Pick<ApiImportBatchItem, "entryDate" | "amount" | "summary" | "counterparty" | "categoryId" | "subcategoryId">,
) {
  return requestJson<ApiImportBatch>(`/api/imports/${batchId}/items/${itemId}`, {
    method: "PATCH",
    headers: {
      "Content-Type": "application/json",
    },
    body: JSON.stringify(payload),
  });
}

export function deleteImportBatchItemRequest(batchId: number, itemId: number) {
  return requestJson<ApiImportBatch>(`/api/imports/${batchId}/items/${itemId}`, {
    method: "DELETE",
  });
}

export async function deleteImportBatchRequest(batchId: number) {
  const response = await fetch(buildApiUrl(`/api/imports/${batchId}`), {
    method: "DELETE",
  });

  if (!response.ok) {
    throw new Error(`API request failed: ${response.status} ${response.statusText}`);
  }
}

export function commitImportBatchRequest(batchId: number, itemIds?: number[]) {
  return requestJson<ApiImportBatch>(`/api/imports/${batchId}/commit`, {
    method: "POST",
    headers: {
      "Content-Type": "application/json",
    },
    body: JSON.stringify(itemIds ? { itemIds } : {}),
  });
}

export async function deleteTransactionRequest(transactionId: number) {
  const response = await fetch(buildApiUrl(`/api/transactions/${transactionId}`), {
    method: "DELETE",
  });

  if (!response.ok) {
    throw new Error(`API request failed: ${response.status} ${response.statusText}`);
  }
}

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

export type ApiUser = {
  id: number;
  email: string;
  createdAt: string;
};

export type ApiAuthSession = {
  token: string;
  expiresAt: string;
  user: ApiUser;
};

const DEFAULT_API_BASE_URL = "http://127.0.0.1:8080";
const AUTH_STORAGE_KEY = "accounting.auth.session";

type ApiRequestOptions = RequestInit & {
  token?: string;
};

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

function getClientAuthToken() {
  if (typeof window === "undefined") {
    return "";
  }

  const rawSession = window.localStorage.getItem(AUTH_STORAGE_KEY);
  if (!rawSession) {
    return "";
  }

  try {
    const session = JSON.parse(rawSession) as ApiAuthSession;
    return session.token ?? "";
  } catch {
    return "";
  }
}

function withAuthHeaders(init?: ApiRequestOptions): RequestInit {
  const headers = new Headers(init?.headers);
  const token = init?.token ?? getClientAuthToken();
  if (token) {
    headers.set("Authorization", `Bearer ${token}`);
  }

  const { token: _token, ...requestInit } = init ?? {};
  return {
    ...requestInit,
    headers,
  };
}

async function requestJson<T>(path: string, init?: ApiRequestOptions): Promise<T> {
  const response = await fetch(buildApiUrl(path), withAuthHeaders(init));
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

export function registerRequest(payload: { email: string; password: string }) {
  return requestJson<ApiAuthSession>("/api/auth/register", {
    method: "POST",
    headers: {
      "Content-Type": "application/json",
    },
    body: JSON.stringify(payload),
  });
}

export function loginRequest(payload: { email: string; password: string }) {
  return requestJson<ApiAuthSession>("/api/auth/login", {
    method: "POST",
    headers: {
      "Content-Type": "application/json",
    },
    body: JSON.stringify(payload),
  });
}

export function getCurrentUserRequest(token: string) {
  return requestJson<ApiUser>("/api/auth/me", {
    cache: "no-store",
    headers: {
      Authorization: `Bearer ${token}`,
    },
  });
}

export async function logoutRequest(token: string) {
  const response = await fetch(buildApiUrl("/api/auth/logout"), {
    method: "POST",
    headers: {
      Authorization: `Bearer ${token}`,
    },
  });

  if (!response.ok) {
    throw new Error(`API request failed: ${response.status} ${response.statusText}`);
  }
}

export function getTransactionsRequest(token?: string) {
  return requestJson<ApiTransaction[]>("/api/transactions", {
    cache: "no-store",
    token,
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

export function getImportBatchesRequest(token?: string) {
  return requestJson<ApiImportBatch[]>("/api/imports", {
    cache: "no-store",
    token,
  });
}

export function getImportBatchRequest(id: number, token?: string) {
  return requestJson<ApiImportBatch>(`/api/imports/${id}`, {
    cache: "no-store",
    token,
  });
}

export async function uploadImportFileRequest(file: File) {
  const formData = new FormData();
  formData.append("file", file);

  const response = await fetch(buildApiUrl("/api/imports/upload"), {
    method: "POST",
    headers: withAuthHeaders().headers,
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
    headers: withAuthHeaders().headers,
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
    headers: withAuthHeaders().headers,
  });

  if (!response.ok) {
    throw new Error(`API request failed: ${response.status} ${response.statusText}`);
  }
}

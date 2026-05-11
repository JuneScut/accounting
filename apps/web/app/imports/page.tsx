import React from "react";
import { cookies } from "next/headers";

import { AuthGate } from "../../components/auth/auth-gate";
import { ImportsPageClient } from "../../components/imports/imports-page-client";
import { getCategoriesRequest, getImportBatchRequest, getImportBatchesRequest } from "../../lib/api";
import { AUTH_TOKEN_COOKIE_NAME } from "../../lib/auth";

export const dynamic = "force-dynamic";

async function getAuthTokenFromCookies() {
  try {
    return (await cookies()).get(AUTH_TOKEN_COOKIE_NAME)?.value;
  } catch {
    return undefined;
  }
}

export default async function ImportsPage() {
  const authToken = await getAuthTokenFromCookies();
  const [batchesResult, categoriesResult] = await Promise.allSettled([
    getImportBatchesRequest(authToken),
    getCategoriesRequest(),
  ]);
  const batches =
    batchesResult.status === "fulfilled" && Array.isArray(batchesResult.value)
      ? batchesResult.value
      : [];
  const categories =
    categoriesResult.status === "fulfilled" && Array.isArray(categoriesResult.value)
      ? categoriesResult.value
      : [];

  const firstBatch = batches[0];
  const selectedBatchResult =
    firstBatch && !firstBatch.items?.length
      ? await Promise.allSettled([getImportBatchRequest(firstBatch.id, authToken)])
      : null;
  const selectedBatch =
    selectedBatchResult?.[0]?.status === "fulfilled"
      ? selectedBatchResult[0].value
      : firstBatch ?? null;

  return (
    <AuthGate>
      <ImportsPageClient
        initialBatches={batches}
        initialSelectedBatch={selectedBatch}
        categories={categories}
      />
    </AuthGate>
  );
}

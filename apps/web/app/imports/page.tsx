import React from "react";

import { ImportsPageClient } from "../../components/imports/imports-page-client";
import { getCategoriesRequest, getImportBatchRequest, getImportBatchesRequest } from "../../lib/api";

export const dynamic = "force-dynamic";

export default async function ImportsPage() {
  const [batchesResult, categoriesResult] = await Promise.allSettled([
    getImportBatchesRequest(),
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
      ? await Promise.allSettled([getImportBatchRequest(firstBatch.id)])
      : null;
  const selectedBatch =
    selectedBatchResult?.[0]?.status === "fulfilled"
      ? selectedBatchResult[0].value
      : firstBatch ?? null;

  return (
    <ImportsPageClient
      initialBatches={batches}
      initialSelectedBatch={selectedBatch}
      categories={categories}
    />
  );
}

import React from "react";

import { LedgerPageClient } from "../components/ledger/ledger-page-client";
import { MobileAppShell } from "../components/mobile/app-shell";
import { getCategoriesRequest, getTransactionsRequest } from "../lib/api";
import { buildManualEntryCategories, buildMobileLedgerData } from "../lib/ledger-data";
import { getCurrentMonthParam, buildMonthHref, normalizeMonthParam, shiftMonth } from "../lib/month";

export const dynamic = "force-dynamic";

export default async function HomePage({
  searchParams,
}: {
  searchParams?: Promise<{ month?: string | string[] }>;
}) {
  const resolvedSearchParams = searchParams ? await searchParams : undefined;
  const monthParam = normalizeMonthParam(resolvedSearchParams?.month);
  const [categoriesResult, transactionsResult] = await Promise.allSettled([
    getCategoriesRequest(),
    getTransactionsRequest(),
  ]);
  const categories =
    categoriesResult.status === "fulfilled" && Array.isArray(categoriesResult.value)
      ? categoriesResult.value
      : [];
  const transactions =
    transactionsResult.status === "fulfilled" && Array.isArray(transactionsResult.value)
      ? transactionsResult.value
      : [];
  const ledgerData = buildMobileLedgerData(monthParam, categories, transactions);
  const categoriesByMode = buildManualEntryCategories(categories);

  return (
    <MobileAppShell activeTab="ledger">
      <LedgerPageClient
        data={ledgerData}
        categoriesByMode={categoriesByMode}
        monthParam={monthParam}
        resetHref={buildMonthHref("/", getCurrentMonthParam())}
        previousHref={buildMonthHref("/", shiftMonth(monthParam, -1))}
        nextHref={buildMonthHref("/", shiftMonth(monthParam, 1))}
        calendarHref={buildMonthHref("/calendar", monthParam)}
      />
    </MobileAppShell>
  );
}

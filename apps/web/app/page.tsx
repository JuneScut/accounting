import React from "react";
import { cookies } from "next/headers";

import { LedgerPageClient } from "../components/ledger/ledger-page-client";
import { MobileAppShell } from "../components/mobile/app-shell";
import { getCategoriesRequest, getTransactionsRequest } from "../lib/api";
import { AUTH_TOKEN_COOKIE_NAME } from "../lib/auth";
import { buildManualEntryCategories, buildMobileLedgerData } from "../lib/ledger-data";
import { getCurrentMonthParam, buildMonthHref, normalizeMonthParam, shiftMonth } from "../lib/month";

export const dynamic = "force-dynamic";

async function getAuthTokenFromCookies() {
  try {
    return (await cookies()).get(AUTH_TOKEN_COOKIE_NAME)?.value;
  } catch {
    return undefined;
  }
}

export default async function HomePage({
  searchParams,
}: {
  searchParams?: Promise<{ month?: string | string[] }>;
}) {
  const resolvedSearchParams = searchParams ? await searchParams : undefined;
  const authToken = await getAuthTokenFromCookies();
  const monthParam = normalizeMonthParam(resolvedSearchParams?.month);
  const [categoriesResult, transactionsResult] = await Promise.allSettled([
    getCategoriesRequest(),
    getTransactionsRequest(authToken),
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

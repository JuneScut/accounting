import React from "react";

import { CalendarGrid } from "../../components/calendar/calendar-grid";
import { MobileAppShell } from "../../components/mobile/app-shell";
import { MonthSwitcher } from "../../components/mobile/month-switcher";
import { TopActionBar } from "../../components/mobile/top-action-bar";
import { buildMonthHref, normalizeMonthParam, shiftMonth } from "../../lib/month";
import { getMobileCalendarData } from "../../lib/mock-data";

export default async function CalendarPage({
  searchParams,
}: {
  searchParams?: Promise<{ month?: string | string[] }>;
}) {
  const resolvedSearchParams = searchParams ? await searchParams : undefined;
  const monthParam = normalizeMonthParam(resolvedSearchParams?.month);
  const calendarData = getMobileCalendarData(monthParam);

  return (
    <MobileAppShell activeTab="ledger">
      <TopActionBar
        title={calendarData.title}
        centerLabel="日常账本"
        leadingIcon="back"
        trailingIcon="plus"
        leadingHref={buildMonthHref("/", monthParam)}
      />
      <MonthSwitcher
        monthLabel={calendarData.monthLabel}
        previousHref={buildMonthHref("/calendar", shiftMonth(monthParam, -1))}
        nextHref={buildMonthHref("/calendar", shiftMonth(monthParam, 1))}
      />
      <div className="page-stack">
        <CalendarGrid data={calendarData} />
        <p className="calendar-empty-state">{calendarData.emptyStateLabel}</p>
      </div>
    </MobileAppShell>
  );
}

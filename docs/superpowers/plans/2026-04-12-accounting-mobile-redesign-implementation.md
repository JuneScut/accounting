# Accounting Mobile Redesign Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Rebuild the current frontend into a mobile-first accounting app shell with a Japanese-inspired light visual system, ledger home, calendar view, stats view, and an asset placeholder page.

**Architecture:** Keep the existing `apps/web` Next.js app and replace the current single dashboard slice with a small mobile route set driven by shared mock data. Build the redesign through shared layout primitives first, then page-specific components, then route integration and verification so navigation, styling, and data contracts stay coherent.

**Tech Stack:** Next.js App Router, TypeScript, CSS globals with design tokens, React Testing Library, Vitest

---

## File Structure

### App Routes

- Modify: `apps/web/app/layout.tsx` — load Japanese font pairing and root mobile metadata
- Modify: `apps/web/app/globals.css` — replace current dashboard theme with mobile light tokens and shared component styles
- Modify: `apps/web/app/page.tsx` — turn current root route into the ledger page
- Create: `apps/web/app/calendar/page.tsx` — monthly income/expense calendar screen
- Create: `apps/web/app/stats/page.tsx` — long-form statistics screen
- Create: `apps/web/app/assets/page.tsx` — placeholder asset screen

### Shared UI

- Create: `apps/web/components/mobile/app-shell.tsx` — shared mobile viewport wrapper
- Create: `apps/web/components/mobile/top-action-bar.tsx` — circular action buttons and page headers
- Create: `apps/web/components/mobile/month-switcher.tsx` — unified month navigation row
- Create: `apps/web/components/mobile/floating-tab-bar.tsx` — bottom floating navigation
- Create: `apps/web/components/mobile/floating-action-button.tsx` — ledger page add-entry button
- Create: `apps/web/components/mobile/icons.tsx` — consistent SVG icon set

### Ledger Page

- Create: `apps/web/components/ledger/summary-hero-card.tsx` — monthly summary card
- Create: `apps/web/components/ledger/ledger-day-section.tsx` — grouped day section header and list wrapper
- Create: `apps/web/components/ledger/ledger-entry-card.tsx` — individual transaction card

### Calendar Page

- Create: `apps/web/components/calendar/calendar-grid.tsx` — 7-column calendar
- Create: `apps/web/components/calendar/calendar-day-cell.tsx` — single day cell with income/expense summary

### Stats Page

- Create: `apps/web/components/stats/stats-section-card.tsx` — titled stats module wrapper
- Create: `apps/web/components/stats/metric-mini-card.tsx` — small metric tile
- Create: `apps/web/components/stats/trend-chart-panel.tsx` — light trend chart mock
- Create: `apps/web/components/stats/donut-breakdown-panel.tsx` — donut chart and category controls
- Create: `apps/web/components/stats/category-breakdown-list.tsx` — category rows
- Create: `apps/web/components/stats/monthly-summary-table.tsx` — month summary table

### Assets Page

- Create: `apps/web/components/assets/asset-placeholder-panel.tsx` — reusable placeholder module

### Data Contracts

- Modify: `apps/web/lib/types.ts` — add route-specific mobile data types
- Modify: `apps/web/lib/mock-data.ts` — replace current dashboard-only fixtures with ledger/calendar/stats/assets mock datasets
- Create: `apps/web/lib/navigation.ts` — tab items and route helpers

### Tests

- Modify: `apps/web/tests/dashboard.test.tsx` — repurpose this into ledger-page expectations
- Create: `apps/web/tests/calendar.test.tsx` — calendar route rendering test
- Create: `apps/web/tests/stats.test.tsx` — stats route rendering test
- Create: `apps/web/tests/assets.test.tsx` — asset placeholder route rendering test
- Create: `apps/web/tests/navigation.test.tsx` — bottom nav and active-state tests

### Scope Note

This redesign is frontend-only and mock-data-first. Do not block on unfinished backend APIs. The only acceptable data coupling is keeping prop names close to likely future API fields.

### Task 1: Rebuild The Mobile Design System And Shared Shell

**Files:**
- Modify: `apps/web/app/layout.tsx`
- Modify: `apps/web/app/globals.css`
- Create: `apps/web/components/mobile/app-shell.tsx`
- Create: `apps/web/components/mobile/top-action-bar.tsx`
- Create: `apps/web/components/mobile/month-switcher.tsx`
- Create: `apps/web/components/mobile/floating-tab-bar.tsx`
- Create: `apps/web/components/mobile/icons.tsx`
- Create: `apps/web/lib/navigation.ts`
- Test: `apps/web/tests/navigation.test.tsx`

- [ ] **Step 1: Write the failing mobile shell test**

```tsx
import React from "react";
import { render, screen } from "@testing-library/react";

import { MobileAppShell } from "../components/mobile/app-shell";

describe("MobileAppShell", () => {
  it("renders the floating navigation labels", () => {
    render(
      <MobileAppShell activeTab="ledger">
        <div>body</div>
      </MobileAppShell>,
    );

    expect(screen.getByText("账本")).toBeInTheDocument();
    expect(screen.getByText("资产")).toBeInTheDocument();
    expect(screen.getByText("统计")).toBeInTheDocument();
  });
});
```

- [ ] **Step 2: Run the shell test to verify it fails**

Run: `cd apps/web && npm test -- --run tests/navigation.test.tsx`
Expected: FAIL because `MobileAppShell` and the floating navigation do not exist yet

- [ ] **Step 3: Add the minimal shared shell and navigation primitives**

```tsx
export function MobileAppShell({
  activeTab,
  children,
}: {
  activeTab: "ledger" | "assets" | "stats";
  children: React.ReactNode;
}) {
  return (
    <main className="mobile-page">
      <div className="mobile-viewport">{children}</div>
      <FloatingTabBar activeTab={activeTab} />
    </main>
  );
}
```

```ts
export const mobileTabs = [
  { id: "ledger", href: "/", label: "账本" },
  { id: "assets", href: "/assets", label: "资产" },
  { id: "stats", href: "/stats", label: "统计" },
] as const;
```

```css
:root {
  --bg: #f7f3ee;
  --surface: #fffdf8;
  --surface-muted: #eef2f7;
  --ink: #182131;
  --ink-soft: #667085;
  --line: rgba(24, 33, 49, 0.08);
  --accent-blue: #5b8def;
  --accent-green: #4da98d;
  --accent-coral: #e5856c;
  --accent-gold: #d2ad52;
}
```

- [ ] **Step 4: Re-run the shell test**

Run: `cd apps/web && npm test -- --run tests/navigation.test.tsx`
Expected: PASS

- [ ] **Step 5: Record the checkpoint**

Because this workspace is not a git repository, do not commit.
Instead, note the completed files in your progress update before moving to Task 2.

### Task 2: Expand Mock Data And Types For All Mobile Screens

**Files:**
- Modify: `apps/web/lib/types.ts`
- Modify: `apps/web/lib/mock-data.ts`
- Test: `apps/web/tests/navigation.test.tsx`

- [ ] **Step 1: Write the failing mock-data shape test**

```tsx
import { mobileLedgerData, mobileStatsData, mobileCalendarData } from "../lib/mock-data";

describe("mobile mock data", () => {
  it("exposes the three redesigned page datasets", () => {
    expect(mobileLedgerData.groupedEntries.length).toBeGreaterThan(0);
    expect(mobileCalendarData.days.length).toBeGreaterThan(0);
    expect(mobileStatsData.categoryBreakdown.length).toBeGreaterThan(0);
  });
});
```

- [ ] **Step 2: Run the data-shape test to verify it fails**

Run: `cd apps/web && npm test -- --run tests/navigation.test.tsx`
Expected: FAIL because the new mock data exports do not exist

- [ ] **Step 3: Define the route-specific types and fixtures**

```ts
export type LedgerDayGroup = {
  dateLabel: string;
  weekdayLabel: string;
  totalExpense: string;
  entries: {
    id: string;
    category: string;
    time: string;
    amount: string;
    tone: "expense" | "income" | "refund";
    icon: "shirt" | "gift" | "bottle" | "phone" | "fruit";
  }[];
};
```

```ts
export const mobileCalendarData = {
  monthLabel: "2026年03月",
  days: [
    { day: 1, expense: "-44.3", income: "+0", lunarLabel: "", isCurrentMonth: true },
  ],
};
```

- [ ] **Step 4: Re-run the data-shape test**

Run: `cd apps/web && npm test -- --run tests/navigation.test.tsx`
Expected: PASS

- [ ] **Step 5: Record the checkpoint**

Because this workspace is not a git repository, do not commit.
Instead, note the completed files in your progress update before moving to Task 3.

### Task 3: Replace The Root Route With The Ledger Screen

**Files:**
- Modify: `apps/web/app/page.tsx`
- Create: `apps/web/components/ledger/summary-hero-card.tsx`
- Create: `apps/web/components/ledger/ledger-day-section.tsx`
- Create: `apps/web/components/ledger/ledger-entry-card.tsx`
- Create: `apps/web/components/mobile/floating-action-button.tsx`
- Modify: `apps/web/tests/dashboard.test.tsx`

- [ ] **Step 1: Rewrite the failing ledger page test**

```tsx
import React from "react";
import { render, screen } from "@testing-library/react";

import HomePage from "../app/page";

describe("LedgerPage", () => {
  it("shows the month summary and grouped ledger entries", () => {
    render(<HomePage />);

    expect(screen.getByText("日常账本")).toBeInTheDocument();
    expect(screen.getByText("2026年3月")).toBeInTheDocument();
    expect(screen.getByText("本月结余")).toBeInTheDocument();
    expect(screen.getByText("03/16")).toBeInTheDocument();
    expect(screen.getByText("服饰")).toBeInTheDocument();
  });
});
```

- [ ] **Step 2: Run the ledger page test to verify it fails**

Run: `cd apps/web && npm test -- --run tests/dashboard.test.tsx`
Expected: FAIL because the current home page still renders the old dashboard structure

- [ ] **Step 3: Implement the new ledger page**

```tsx
export default function HomePage() {
  return (
    <MobileAppShell activeTab="ledger">
      <TopActionBar title="日常账本" />
      <MonthSwitcher
        monthLabel={mobileLedgerData.monthLabel}
        trailingActionLabel="收支日历"
      />
      <SummaryHeroCard summary={mobileLedgerData.summary} />
      {mobileLedgerData.groupedEntries.map((group) => (
        <LedgerDaySection key={group.dateLabel} group={group} />
      ))}
      <FloatingActionButton ariaLabel="记一笔" />
    </MobileAppShell>
  );
}
```

```tsx
export function LedgerEntryCard({ entry }: { entry: LedgerEntry }) {
  return (
    <article className="ledger-entry-card">
      <div className={`ledger-entry-icon tone-${entry.tone}`}>{renderIcon(entry.icon)}</div>
      <div className="ledger-entry-meta">
        <h3>{entry.category}</h3>
        <p>{entry.time}</p>
      </div>
      <strong>{entry.amount}</strong>
    </article>
  );
}
```

- [ ] **Step 4: Re-run the ledger page test**

Run: `cd apps/web && npm test -- --run tests/dashboard.test.tsx`
Expected: PASS

- [ ] **Step 5: Run the current suite to confirm nothing regressed**

Run: `cd apps/web && npm test`
Expected: PASS

### Task 4: Build The Calendar Route And Month Grid

**Files:**
- Create: `apps/web/app/calendar/page.tsx`
- Create: `apps/web/components/calendar/calendar-grid.tsx`
- Create: `apps/web/components/calendar/calendar-day-cell.tsx`
- Create: `apps/web/tests/calendar.test.tsx`

- [ ] **Step 1: Write the failing calendar page test**

```tsx
import React from "react";
import { render, screen } from "@testing-library/react";

import CalendarPage from "../app/calendar/page";

describe("CalendarPage", () => {
  it("renders the month grid and empty-state footer", () => {
    render(<CalendarPage />);

    expect(screen.getByText("2026年03月")).toBeInTheDocument();
    expect(screen.getByText("周日")).toBeInTheDocument();
    expect(screen.getByText("暂无数据")).toBeInTheDocument();
  });
});
```

- [ ] **Step 2: Run the calendar test to verify it fails**

Run: `cd apps/web && npm test -- --run tests/calendar.test.tsx`
Expected: FAIL because the calendar route does not exist yet

- [ ] **Step 3: Implement the calendar route and grid**

```tsx
export default function CalendarPage() {
  return (
    <MobileAppShell activeTab="ledger">
      <TopActionBar title="日常账本" leadingIcon="back" trailingIcon="plus" />
      <MonthSwitcher monthLabel={mobileCalendarData.monthLabel} />
      <CalendarGrid days={mobileCalendarData.days} />
      <section className="calendar-empty-state">暂无数据</section>
    </MobileAppShell>
  );
}
```

```tsx
export function CalendarDayCell({ day }: { day: CalendarDay }) {
  return (
    <div className={`calendar-day${day.isCurrentMonth ? "" : " is-muted"}`}>
      <strong>{day.day}</strong>
      <span>{day.expense}</span>
      <span>{day.income}</span>
      <small>{day.lunarLabel}</small>
    </div>
  );
}
```

- [ ] **Step 4: Re-run the calendar test**

Run: `cd apps/web && npm test -- --run tests/calendar.test.tsx`
Expected: PASS

- [ ] **Step 5: Run the suite again**

Run: `cd apps/web && npm test`
Expected: PASS

### Task 5: Build The Stats Route With Section Cards, Trend, Donut, And Table

**Files:**
- Create: `apps/web/app/stats/page.tsx`
- Create: `apps/web/components/stats/stats-section-card.tsx`
- Create: `apps/web/components/stats/metric-mini-card.tsx`
- Create: `apps/web/components/stats/trend-chart-panel.tsx`
- Create: `apps/web/components/stats/donut-breakdown-panel.tsx`
- Create: `apps/web/components/stats/category-breakdown-list.tsx`
- Create: `apps/web/components/stats/monthly-summary-table.tsx`
- Create: `apps/web/tests/stats.test.tsx`

- [ ] **Step 1: Write the failing stats page test**

```tsx
import React from "react";
import { render, screen } from "@testing-library/react";

import StatsPage from "../app/stats/page";

describe("StatsPage", () => {
  it("renders summary cards, category detail, and monthly table", () => {
    render(<StatsPage />);

    expect(screen.getByText("统计")).toBeInTheDocument();
    expect(screen.getByText("收支统计")).toBeInTheDocument();
    expect(screen.getByText("净资产趋势图")).toBeInTheDocument();
    expect(screen.getByText("支出分类详情")).toBeInTheDocument();
    expect(screen.getByText("月账单汇总 (CNY)")).toBeInTheDocument();
  });
});
```

- [ ] **Step 2: Run the stats test to verify it fails**

Run: `cd apps/web && npm test -- --run tests/stats.test.tsx`
Expected: FAIL because the stats route and components do not exist

- [ ] **Step 3: Implement the stats route and sections**

```tsx
export default function StatsPage() {
  return (
    <MobileAppShell activeTab="stats">
      <TopActionBar title="统计" />
      <section className="stats-filter-strip">
        {["周", "月", "年", "全部", "范围"].map((label) => (
          <button key={label} type="button">{label}</button>
        ))}
      </section>
      <MonthSwitcher monthLabel={mobileStatsData.monthLabel} />
      <StatsSectionCard title="收支统计">
        <MetricMiniCard label="支出" value="¥919.55" />
      </StatsSectionCard>
      <TrendChartPanel data={mobileStatsData.trendSeries} />
      <DonutBreakdownPanel data={mobileStatsData.categoryBreakdown} />
      <MonthlySummaryTable rows={mobileStatsData.monthlyTable} />
    </MobileAppShell>
  );
}
```

```tsx
export function StatsSectionCard({
  title,
  children,
}: {
  title: string;
  children: React.ReactNode;
}) {
  return (
    <section className="stats-section-card">
      <header>
        <h2>{title}</h2>
      </header>
      {children}
    </section>
  );
}
```

- [ ] **Step 4: Re-run the stats test**

Run: `cd apps/web && npm test -- --run tests/stats.test.tsx`
Expected: PASS

- [ ] **Step 5: Run the suite again**

Run: `cd apps/web && npm test`
Expected: PASS

### Task 6: Add The Asset Placeholder Route And Final Route Integration

**Files:**
- Create: `apps/web/app/assets/page.tsx`
- Create: `apps/web/components/assets/asset-placeholder-panel.tsx`
- Create: `apps/web/tests/assets.test.tsx`
- Modify: `apps/web/components/mobile/floating-tab-bar.tsx`

- [ ] **Step 1: Write the failing asset page test**

```tsx
import React from "react";
import { render, screen } from "@testing-library/react";

import AssetsPage from "../app/assets/page";

describe("AssetsPage", () => {
  it("renders the coming-soon asset placeholder modules", () => {
    render(<AssetsPage />);

    expect(screen.getByText("资产")).toBeInTheDocument();
    expect(screen.getByText("资产视图即将上线")).toBeInTheDocument();
    expect(screen.getByText("账户总览")).toBeInTheDocument();
  });
});
```

- [ ] **Step 2: Run the asset page test to verify it fails**

Run: `cd apps/web && npm test -- --run tests/assets.test.tsx`
Expected: FAIL because the asset route does not exist

- [ ] **Step 3: Implement the placeholder route and nav integration**

```tsx
export default function AssetsPage() {
  return (
    <MobileAppShell activeTab="assets">
      <TopActionBar title="资产" />
      <section className="asset-coming-soon-card">
        <h2>资产视图即将上线</h2>
        <p>先保留导航位置，后续接入账户、负债与净资产能力。</p>
      </section>
      <AssetPlaceholderPanel title="账户总览" />
      <AssetPlaceholderPanel title="负债追踪" />
      <AssetPlaceholderPanel title="净资产趋势" />
    </MobileAppShell>
  );
}
```

- [ ] **Step 4: Re-run the asset page test**

Run: `cd apps/web && npm test -- --run tests/assets.test.tsx`
Expected: PASS

- [ ] **Step 5: Run the full test suite**

Run: `cd apps/web && npm test`
Expected: PASS

### Task 7: Verify Production Build And Polish Mobile Constraints

**Files:**
- Modify: `apps/web/app/globals.css`
- Modify: `apps/web/README` paths only if needed via root `README.md`
- Verify: `apps/web/app/**/*.tsx`
- Verify: `apps/web/components/**/*.tsx`

- [ ] **Step 1: Add final mobile polish rules**

Ensure the global stylesheet includes:

```css
body {
  min-height: 100dvh;
  overflow-x: hidden;
  touch-action: manipulation;
}

.mobile-viewport {
  padding-bottom: 132px;
}

.data-table-scroll {
  overflow-x: auto;
}
```

- [ ] **Step 2: Run the full unit test suite**

Run: `cd apps/web && npm test`
Expected: PASS

- [ ] **Step 3: Run the production build**

Run: `cd apps/web && npm run build`
Expected: PASS with routes for `/`, `/calendar`, `/stats`, and `/assets`

- [ ] **Step 4: Update root README if command guidance changed**

Add or revise the frontend notes to mention the mobile routes:

```md
- `/` 账本页
- `/calendar` 收支日历
- `/stats` 统计页
- `/assets` 资产占位页
```

- [ ] **Step 5: Record the final checkpoint**

Because this workspace is not a git repository, do not commit.
Instead, report the verification commands and changed files in the completion summary.

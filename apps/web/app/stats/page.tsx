import React from "react";

import { DonutBreakdownPanel } from "../../components/stats/donut-breakdown-panel";
import { MonthlySummaryTable } from "../../components/stats/monthly-summary-table";
import { StatsSectionCard } from "../../components/stats/stats-section-card";
import { TrendChartPanel } from "../../components/stats/trend-chart-panel";
import { MobileAppShell } from "../../components/mobile/app-shell";
import { MonthSwitcher } from "../../components/mobile/month-switcher";
import { TopActionBar } from "../../components/mobile/top-action-bar";
import { mobileStatsData } from "../../lib/mock-data";

export default function StatsPage() {
  return (
    <MobileAppShell activeTab="stats">
      <TopActionBar title={mobileStatsData.title} leadingIcon="more" trailingIcon="user" />
      <div className="stats-filter-strip" role="tablist" aria-label="统计范围">
        {mobileStatsData.timeRanges.map((range) => (
          <button
            key={range}
            type="button"
            className={`stats-filter-chip${range === mobileStatsData.activeRange ? " is-active" : ""}`}
            aria-pressed={range === mobileStatsData.activeRange}
          >
            {range}
          </button>
        ))}
      </div>
      <MonthSwitcher monthLabel={mobileStatsData.monthLabel} />
      <div className="page-stack">
        {mobileStatsData.summarySections.map((section) => (
          <StatsSectionCard key={section.title} section={section} />
        ))}
        <TrendChartPanel title="净资产趋势图" points={mobileStatsData.trendSeries} />
        <DonutBreakdownPanel items={mobileStatsData.categoryBreakdown} totalExpense="¥919.55" />
        <MonthlySummaryTable rows={mobileStatsData.monthlyTable} />
      </div>
    </MobileAppShell>
  );
}

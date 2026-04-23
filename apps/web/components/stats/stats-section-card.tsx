import React from "react";

import type { StatsSection } from "../../lib/types";
import {
  CoinsIcon,
  LedgerTabIcon,
  PieIcon,
  SwapIcon,
  TrendIcon,
} from "../mobile/icons";
import { MetricMiniCard } from "./metric-mini-card";

function renderSectionIcon(icon: StatsSection["icon"]) {
  switch (icon) {
    case "coins":
      return <CoinsIcon />;
    case "ledger":
      return <LedgerTabIcon />;
    case "swap":
      return <SwapIcon />;
    case "trend":
      return <TrendIcon />;
    case "pie":
    default:
      return <PieIcon />;
  }
}

export function StatsSectionCard({ section }: { section: StatsSection }) {
  return (
    <section className="stats-section-card">
      <header className="stats-section-card__header">
        <div className="stats-section-card__title">
          <span className="stats-icon-badge">{renderSectionIcon(section.icon)}</span>
          <span>{section.title}</span>
        </div>
        <span className="stats-section-card__chevron">›</span>
      </header>
      <div className="metric-mini-grid">
        {section.metrics.map((metric) => (
          <MetricMiniCard key={metric.label} metric={metric} />
        ))}
      </div>
    </section>
  );
}

import React from "react";

import type { StatsMetric } from "../../lib/types";

export function MetricMiniCard({ metric }: { metric: StatsMetric }) {
  return (
    <article className="metric-mini-card">
      <div className="metric-mini-card__label">{metric.label}</div>
      <div className="metric-mini-card__value">{metric.value}</div>
    </article>
  );
}

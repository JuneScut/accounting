import React from "react";

import type { TrendPoint } from "../../lib/types";
import { TrendIcon } from "../mobile/icons";

function getPointOffset(point: TrendPoint, index: number, total: number) {
  const horizontal = total === 1 ? 50 : (index / (total - 1)) * 90 + 5;
  const vertical = 84 - point.value * 42;

  return {
    left: `${horizontal}%`,
    bottom: `${Math.max(24, vertical)}px`,
  };
}

export function TrendChartPanel({
  title,
  points,
}: {
  title: string;
  points: TrendPoint[];
}) {
  return (
    <section className="chart-panel">
      <header className="chart-panel__header">
        <div className="chart-panel__title">
          <span className="stats-icon-badge">
            <TrendIcon />
          </span>
          <span>{title}</span>
        </div>
        <div className="chart-panel__meta">3月12日 ¥0.00</div>
      </header>
      <div className="trend-grid">
        <div className="trend-grid__line" />
        {points.map((point, index) => (
          <div
            key={point.label}
            className="trend-grid__point"
            style={getPointOffset(point, index, points.length)}
            aria-label={point.label}
            title={`${point.label} ${point.value}`}
          />
        ))}
      </div>
      <div className="trend-axis">
        {points.map((point) => (
          <span key={point.label}>{point.label}</span>
        ))}
      </div>
      <div className="trend-toggle" role="tablist" aria-label="趋势维度">
        <button type="button" className="is-active">
          净资产
        </button>
        <button type="button">总资产</button>
        <button type="button">总负债</button>
      </div>
    </section>
  );
}

import React from "react";

import type { LedgerSummary } from "../../lib/types";

export function SummaryHeroCard({ summary }: { summary: LedgerSummary }) {
  return (
    <section className="summary-hero-card">
      <div className="summary-hero-card__eyebrow">
        <span className="summary-hero-card__dot" />
        <span>{summary.eyebrow}</span>
      </div>
      <p className="summary-hero-card__amount">{summary.amount}</p>
      <div className="summary-hero-card__supporting">
        {summary.supporting.map((item) => (
          <div key={item.label} className="summary-hero-card__supporting-item">
            <span>{item.label}</span>
            <strong>{item.value}</strong>
          </div>
        ))}
      </div>
      <div className="summary-hero-card__metrics">
        {summary.metrics.map((metric) => (
          <article key={metric.label} className={`summary-metric tone-${metric.tone}`}>
            <div className="summary-metric__label">{metric.label}</div>
            <div className="summary-metric__value">{metric.value}</div>
          </article>
        ))}
      </div>
    </section>
  );
}

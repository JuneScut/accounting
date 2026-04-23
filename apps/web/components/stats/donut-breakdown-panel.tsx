import React from "react";

import type { CategoryBreakdownItem } from "../../lib/types";
import { PieIcon } from "../mobile/icons";
import { CategoryBreakdownList } from "./category-breakdown-list";

export function DonutBreakdownPanel({
  items,
  totalExpense,
}: {
  items: CategoryBreakdownItem[];
  totalExpense: string;
}) {
  return (
    <section className="chart-panel">
      <header className="chart-panel__header">
        <div className="chart-panel__title">
          <span className="stats-icon-badge">
            <PieIcon />
          </span>
          <span>支出分类详情</span>
        </div>
        <div className="chart-panel__meta">显示环比金额</div>
      </header>
      <div className="donut-layout">
        <div className="donut-chart">
          <div className="donut-chart__center">
            <div>
              <small>总支出</small>
              <strong>{totalExpense}</strong>
            </div>
          </div>
        </div>
        <div className="donut-toggle" role="tablist" aria-label="收支切换">
          <button type="button" className="is-active">
            支出
          </button>
          <button type="button">收入</button>
        </div>
      </div>
      <CategoryBreakdownList items={items} />
    </section>
  );
}

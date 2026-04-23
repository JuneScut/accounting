import React from "react";

import type { MonthlySummaryRow } from "../../lib/types";

export function MonthlySummaryTable({ rows }: { rows: MonthlySummaryRow[] }) {
  return (
    <section className="chart-panel">
      <header className="chart-panel__header">
        <div className="chart-panel__title">
          <span>月账单汇总 (CNY)</span>
        </div>
        <div className="chart-panel__meta">显示结余颜色</div>
      </header>
      <div className="data-table-scroll">
        <table className="monthly-summary-table">
          <thead>
            <tr>
              <th>日期</th>
              <th>支出</th>
              <th>收入</th>
              <th>结余</th>
            </tr>
          </thead>
          <tbody>
            {rows.map((row) => (
              <tr key={row.label}>
                <td>{row.label}</td>
                <td>{row.expense}</td>
                <td>{row.income}</td>
                <td className={row.balance.startsWith("-") ? "is-balance-negative" : undefined}>
                  {row.balance}
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </section>
  );
}

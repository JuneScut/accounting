import React from "react";

import type { CategoryBreakdownItem } from "../../lib/types";

export function CategoryBreakdownList({
  items,
}: {
  items: CategoryBreakdownItem[];
}) {
  return (
    <div className="category-breakdown-list">
      {items.map((item) => (
        <article key={item.name} className="category-breakdown-row">
          <div>
            <div className="category-breakdown-row__name">
              <span
                className="category-breakdown-row__dot"
                style={{ backgroundColor: item.color }}
              />
              <span>
                {item.name} {item.percent}
              </span>
            </div>
            <div className="category-breakdown-row__progress">
              <span
                className="category-breakdown-row__progress-fill"
                style={{ width: item.percent }}
              />
            </div>
          </div>
          <div className="category-breakdown-row__meta">
            <div>{item.amount}</div>
            <div>{item.count}</div>
          </div>
        </article>
      ))}
    </div>
  );
}

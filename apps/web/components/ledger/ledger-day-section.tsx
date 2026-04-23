import React from "react";

import type { LedgerDayGroup, LedgerEntry } from "../../lib/types";
import { LedgerEntryCard } from "./ledger-entry-card";

export function LedgerDaySection({
  group,
  onDeleteEntry,
}: {
  group: LedgerDayGroup;
  onDeleteEntry?: (entry: LedgerEntry) => Promise<void> | void;
}) {
  return (
    <section className="ledger-day-section">
      <header className="ledger-day-section__header">
        <div className="ledger-day-section__date">
          <span>{group.dateLabel}</span>
          <span>{group.weekdayLabel}</span>
        </div>
        <div>支出: {group.totalExpense}</div>
      </header>
      <div className="ledger-day-section__entries">
        {group.entries.map((entry) => (
          <LedgerEntryCard key={entry.id} entry={entry} onDelete={onDeleteEntry} />
        ))}
      </div>
    </section>
  );
}

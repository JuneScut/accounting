"use client";

import React from "react";

import { createTransactionRequest, deleteTransactionRequest } from "../../lib/api";
import type { LedgerEntry, ManualEntryCategoryMap, MobileLedgerData } from "../../lib/types";
import { FloatingActionButton } from "../mobile/floating-action-button";
import { MonthSwitcher } from "../mobile/month-switcher";
import { TopActionBar } from "../mobile/top-action-bar";
import { LedgerDaySection } from "./ledger-day-section";
import { ManualEntrySheet, insertEntryIntoGroups } from "./manual-entry-sheet";
import { SummaryHeroCard } from "./summary-hero-card";

type LedgerPageClientProps = {
  data: MobileLedgerData;
  categoriesByMode: ManualEntryCategoryMap;
  monthParam: string;
  resetHref: string;
  previousHref: string;
  nextHref: string;
  calendarHref: string;
};

function parseCurrency(value: string) {
  const normalized = value.replace(/[^\d.-]/g, "");
  return normalized ? Number(normalized) : 0;
}

function formatCurrency(amount: number) {
  return `¥${new Intl.NumberFormat("zh-CN", {
    minimumFractionDigits: 2,
    maximumFractionDigits: 2,
  }).format(amount)}`;
}

function formatBalance(amount: number) {
  if (amount < 0) {
    return `-¥${new Intl.NumberFormat("zh-CN", {
      minimumFractionDigits: 2,
      maximumFractionDigits: 2,
    }).format(Math.abs(amount))}`;
  }

  return formatCurrency(amount);
}

function getEntryAmountValue(entry: LedgerEntry) {
  if (typeof entry.amountValue === "number") {
    return entry.amountValue;
  }
  return Number(entry.amount.replace(/[^\d.-]/g, "")) || 0;
}

function getEntryType(entry: LedgerEntry) {
  if (entry.transactionType) {
    return entry.transactionType;
  }
  if (entry.tone === "income") {
    return "income";
  }
  if (entry.tone === "refund") {
    return "refund";
  }
  if (entry.tone === "neutral") {
    return "transfer";
  }
  return "expense";
}

function buildExpenseLabel(entries: LedgerEntry[]) {
  const total = entries.reduce((sum, entry) => {
    return getEntryType(entry) === "expense" ? sum + getEntryAmountValue(entry) : sum;
  }, 0);
  return `¥${total.toFixed(2)}`;
}

export function LedgerPageClient({
  data,
  categoriesByMode,
  monthParam,
  resetHref,
  previousHref,
  nextHref,
  calendarHref,
}: LedgerPageClientProps) {
  const [clientData, setClientData] = React.useState(data);
  const [sheetOpen, setSheetOpen] = React.useState(false);
  const latestGroup = clientData.groupedEntries[0];
  const defaultSelectedDate = latestGroup
    ? `${monthParam}-${latestGroup.dateLabel.split("/")[1]}`
    : undefined;

  React.useEffect(() => {
    setClientData(data);
  }, [data, monthParam]);

  const removeEntry = React.useCallback((entry: LedgerEntry) => {
    setClientData((current) => {
      const nextGroups = current.groupedEntries
        .map((group) => {
          const nextEntries = group.entries.filter((item) => item.id !== entry.id);
          if (nextEntries.length === 0) {
            return null;
          }

          return {
            ...group,
            entries: nextEntries,
            totalExpense: buildExpenseLabel(nextEntries),
          };
        })
        .filter((group): group is NonNullable<typeof group> => group !== null);

      const entryAmount = getEntryAmountValue(entry);
      const entryType = getEntryType(entry);
      const expenseValue = parseCurrency(current.summary.metrics[0]?.value ?? "¥0.00");
      const incomeValue = parseCurrency(current.summary.metrics[1]?.value ?? "¥0.00");
      const refundValue = parseCurrency(current.summary.metrics[2]?.value ?? "¥0.00");
      const nextExpense = entryType === "expense" ? Math.max(0, expenseValue - entryAmount) : expenseValue;
      const nextIncome = entryType === "income" ? Math.max(0, incomeValue - entryAmount) : incomeValue;
      const nextRefund = entryType === "refund" ? Math.max(0, refundValue - entryAmount) : refundValue;
      const nextBalance = nextIncome + nextRefund - nextExpense;

      return {
        ...current,
        summary: {
          ...current.summary,
          amount: formatBalance(nextBalance),
          supporting: current.summary.supporting.map((item) => {
            const currentCount = Number(item.value.replace(/[^\d]/g, "")) || 0;
            if (item.label === "收入笔数") {
              return {
                ...item,
                value: `${entryType === "income" ? Math.max(0, currentCount - 1) : currentCount} 笔`,
              };
            }
            if (item.label === "支出笔数") {
              return {
                ...item,
                value: `${entryType === "expense" ? Math.max(0, currentCount - 1) : currentCount} 笔`,
              };
            }
            return item;
          }),
          metrics: [
            { ...current.summary.metrics[0], value: formatCurrency(nextExpense) },
            { ...current.summary.metrics[1], value: formatCurrency(nextIncome) },
            { ...current.summary.metrics[2], value: formatCurrency(nextRefund) },
          ],
        },
        groupedEntries: nextGroups,
      };
    });
  }, []);

  return (
    <>
      <TopActionBar
        title={data.title}
        centerLabel="返回本月"
        centerHref={resetHref}
        leadingIcon="more"
        leadingHref="/imports"
        leadingAriaLabel="导入管理"
        trailingIcon="user"
      />
      <MonthSwitcher
        monthLabel={clientData.monthLabel}
        previousHref={previousHref}
        nextHref={nextHref}
        trailingActionLabel="收支日历"
        trailingActionHref={calendarHref}
      />
      <div className="page-stack">
        <SummaryHeroCard summary={clientData.summary} />
        {clientData.groupedEntries.length > 0 ? (
          <div className="ledger-list">
            {clientData.groupedEntries.map((group) => (
              <LedgerDaySection
                key={`${group.dateLabel}-${group.weekdayLabel}`}
                group={group}
                onDeleteEntry={async (entry) => {
                  if (!entry.transactionId) {
                    return;
                  }

                  try {
                    await deleteTransactionRequest(entry.transactionId);
                    removeEntry(entry);
                  } catch (error) {
                    console.error(error);
                  }
                }}
              />
            ))}
          </div>
        ) : (
          <section className="section-surface ledger-empty-state">当前月份暂无账目</section>
        )}
      </div>
      <FloatingActionButton ariaLabel="新增账目" onClick={() => setSheetOpen(true)} />
      {sheetOpen ? (
        <ManualEntrySheet
          categoriesByMode={categoriesByMode}
          defaultSelectedDate={defaultSelectedDate}
          monthParam={monthParam}
          onClose={() => setSheetOpen(false)}
          onSave={async (payload, options) => {
            let created;
            try {
              created = await createTransactionRequest(payload);
            } catch (error) {
              console.error(error);
              return false;
            }
            setClientData((current) => {
              const expenseValue = parseCurrency(current.summary.metrics[0]?.value ?? "¥0.00");
              const incomeValue = parseCurrency(current.summary.metrics[1]?.value ?? "¥0.00");
              const refundValue = parseCurrency(current.summary.metrics[2]?.value ?? "¥0.00");
              const nextExpense = payload.type === "expense" ? expenseValue + payload.amount : expenseValue;
              const nextIncome = payload.type === "income" ? incomeValue + payload.amount : incomeValue;
              const nextRefund = refundValue;
              const nextBalance = nextIncome + nextRefund - nextExpense;

              return {
                ...current,
                summary: {
                  ...current.summary,
                  amount: formatBalance(nextBalance),
                  supporting: current.summary.supporting.map((item) => {
                    if (item.label === "收入笔数") {
                      const currentCount = Number(item.value.replace(/[^\d]/g, "")) || 0;
                      return {
                        ...item,
                        value: `${payload.type === "income" ? currentCount + 1 : currentCount} 笔`,
                      };
                    }
                    if (item.label === "支出笔数") {
                      const currentCount = Number(item.value.replace(/[^\d]/g, "")) || 0;
                      return {
                        ...item,
                        value: `${payload.type === "expense" ? currentCount + 1 : currentCount} 笔`,
                      };
                    }
                    return item;
                  }),
                  metrics: [
                    { ...current.summary.metrics[0], value: formatCurrency(nextExpense) },
                    { ...current.summary.metrics[1], value: formatCurrency(nextIncome) },
                    { ...current.summary.metrics[2], value: formatCurrency(nextRefund) },
                  ],
                },
                groupedEntries: insertEntryIntoGroups(
                  current.groupedEntries,
                  {
                    ...payload.displayEntry,
                    id: `transaction-${created.id}`,
                    transactionId: created.id,
                  },
                  options?.selectedDate ?? payload.selectedDate,
                ),
              };
            });

            return true;
          }}
        />
      ) : null}
    </>
  );
}

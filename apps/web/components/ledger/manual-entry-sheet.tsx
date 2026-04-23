"use client";

import React from "react";

import type {
  LedgerEntry,
  LedgerDayGroup,
  ManualEntryCategory,
  ManualEntryCategoryMap,
  ManualEntryMode,
  ManualEntrySubmitPayload,
  ManualEntrySubcategory,
} from "../../lib/types";
import { formatMonthLabel, shiftMonth } from "../../lib/month";
import { ArrowLeftIcon, ArrowRightIcon, BackspaceIcon, CloseIcon, renderLedgerIcon } from "../mobile/icons";

type ManualEntrySheetProps = {
  categoriesByMode: ManualEntryCategoryMap;
  defaultSelectedDate?: string;
  monthParam: string;
  onClose: () => void;
  onSave: (
    payload: ManualEntrySubmitPayload,
    options?: { keepOpen?: boolean; selectedDate?: string },
  ) => Promise<boolean> | boolean;
};

type DraftState = {
  mode: ManualEntryMode;
  amountInput: string;
  selectedDate: string;
  time: string;
  note: string;
  selectedCategoryId: string;
  selectedSubcategory: ManualEntrySubcategory | null;
};

type DatePickerState = {
  viewMonth: string;
  selectedDate: string;
  time: string;
};

const PICKER_WEEKDAYS = ["周日", "周一", "周二", "周三", "周四", "周五", "周六"];

function getCategoriesForMode(
  categoriesByMode: ManualEntryCategoryMap,
  mode: ManualEntryMode,
) {
  return categoriesByMode[mode];
}

function buildDefaultDraft(
  categoriesByMode: ManualEntryCategoryMap,
  monthParam: string,
  defaultSelectedDate?: string,
  mode: ManualEntryMode = "expense",
): DraftState {
  const categories = getCategoriesForMode(categoriesByMode, mode);

  return {
    mode,
    amountInput: "",
    selectedDate: defaultSelectedDate ?? getDefaultDateForMonth(monthParam),
    time: getCurrentTimeLabel(),
    note: "",
    selectedCategoryId: categories[0]?.id ?? "",
    selectedSubcategory: null,
  };
}

function formatAmountInput(amountInput: string) {
  if (!amountInput || amountInput === ".") {
    return "0.00";
  }

  const numericValue = Number(amountInput);

  if (Number.isNaN(numericValue)) {
    return "0.00";
  }

  return numericValue.toFixed(2);
}

function getCurrentTimeLabel() {
  const now = new Date();
  const hours = `${now.getHours()}`.padStart(2, "0");
  const minutes = `${now.getMinutes()}`.padStart(2, "0");

  return `${hours}:${minutes}`;
}

function getDefaultDateForMonth(monthParam: string, referenceDate = new Date()) {
  const [year, month] = monthParam.split("-").map(Number);
  const lastDay = new Date(year, month, 0).getDate();
  const day = Math.min(referenceDate.getDate(), lastDay);

  return `${monthParam}-${`${day}`.padStart(2, "0")}`;
}

function formatDateTimeChipLabel(selectedDate: string, time: string) {
  const [, month, day] = selectedDate.split("-");

  return `${month}/${day} ${time}`;
}

function buildCalendarDays(viewMonth: string) {
  const [year, month] = viewMonth.split("-").map(Number);
  const firstWeekday = new Date(year, month - 1, 1).getDay();
  const daysInMonth = new Date(year, month, 0).getDate();
  const cellCount = Math.ceil((firstWeekday + daysInMonth) / 7) * 7;

  return Array.from({ length: cellCount }, (_, index) => {
    const dayNumber = index - firstWeekday + 1;

    if (dayNumber < 1 || dayNumber > daysInMonth) {
      return null;
    }

    return `${viewMonth}-${`${dayNumber}`.padStart(2, "0")}`;
  });
}

function appendAmountInput(current: string, next: string) {
  if (next === ".") {
    return current.includes(".") ? current : `${current || "0"}.`;
  }

  if (current === "0" && next !== ".") {
    return next;
  }

  const candidate = `${current}${next}`;
  const [, decimals = ""] = candidate.split(".");

  if (decimals.length > 2) {
    return current;
  }

  return candidate;
}

function buildLedgerEntryFromDraft(
  draft: DraftState,
): LedgerEntry | null {
  if (!draft.selectedSubcategory) {
    return null;
  }

  const amount = Number(formatAmountInput(draft.amountInput));
  if (!amount) {
    return null;
  }

  const tone = draft.mode === "income" ? "income" : draft.mode === "transfer" ? "neutral" : "expense";
  const sign = draft.mode === "income" ? "+" : draft.mode === "transfer" ? "" : "-";

  return {
    id: `manual-${Date.now()}`,
    category: draft.selectedSubcategory.label,
    time: draft.time,
    amount: `${sign}¥${amount.toFixed(2)}`,
    amountValue: amount,
    transactionType: draft.mode,
    tone,
    icon: draft.selectedSubcategory.icon,
    note: draft.note || undefined,
  };
}

function buildOccurredAt(selectedDate: string, time: string) {
  return `${selectedDate}T${time}:00Z`;
}

function canSubmitDraft(draft: DraftState) {
  if (!draft.selectedSubcategory?.apiId || !draft.selectedSubcategory.parentApiId) {
    return false;
  }

  const amount = Number(formatAmountInput(draft.amountInput));

  return amount > 0;
}

export function insertEntryIntoGroups(
  groups: LedgerDayGroup[],
  entry: LedgerEntry,
  selectedDate: string,
) {
  const [year, month, day] = selectedDate.split("-").map(Number);
  const groupKey = `${`${month}`.padStart(2, "0")}/${`${day}`.padStart(2, "0")}`;
  const weekdayFormatter = new Intl.DateTimeFormat("zh-CN", { weekday: "long" });
  const weekdayLabel = weekdayFormatter
    .format(new Date(year, month - 1, day))
    .replace("周", "星期");
  const existingGroup = groups.find((group) => group.dateLabel === groupKey);

  const expenseDelta =
    entry.tone === "expense" || entry.tone === "refund"
      ? Number(entry.amount.replace(/[^\d.-]/g, "")) * -1
      : 0;

  if (existingGroup) {
    const existingExpense = Number(existingGroup.totalExpense.replace(/[^\d.]/g, "")) || 0;

    return groups.map((group) =>
      group.dateLabel === groupKey
        ? {
            ...group,
            totalExpense: `¥${(existingExpense + expenseDelta).toFixed(2)}`,
            entries: [entry, ...group.entries],
          }
        : group,
    );
  }

  return [
    {
      dateLabel: groupKey,
      weekdayLabel,
      totalExpense: `¥${expenseDelta.toFixed(2)}`,
      entries: [entry],
    },
    ...groups,
  ];
}

export function ManualEntrySheet({
  categoriesByMode,
  defaultSelectedDate,
  monthParam,
  onClose,
  onSave,
}: ManualEntrySheetProps) {
  const [draft, setDraft] = React.useState<DraftState>(() =>
    buildDefaultDraft(categoriesByMode, monthParam, defaultSelectedDate),
  );
  const [drawerOpen, setDrawerOpen] = React.useState(false);
  const [datePickerState, setDatePickerState] = React.useState<DatePickerState | null>(null);
  const [isSaving, setIsSaving] = React.useState(false);
  const activeCategories = getCategoriesForMode(categoriesByMode, draft.mode);

  const activeCategory =
    activeCategories.find((category) => category.id === draft.selectedCategoryId) ?? activeCategories[0];
  const amountLabel = formatAmountInput(draft.amountInput);
  const calendarDays = datePickerState ? buildCalendarDays(datePickerState.viewMonth) : [];
  const submitEnabled = canSubmitDraft(draft) && !isSaving;

  const selectCategory = (categoryId: string) => {
    setDraft((current) => ({
      ...current,
      selectedCategoryId: categoryId,
    }));
    setDrawerOpen(true);
  };

  const selectSubcategory = (subcategory: ManualEntrySubcategory) => {
    setDraft((current) => ({
      ...current,
      selectedSubcategory: subcategory,
    }));
    setDrawerOpen(false);
  };

  const openDatePicker = () => {
    setDatePickerState({
      viewMonth: draft.selectedDate.slice(0, 7),
      selectedDate: draft.selectedDate,
      time: draft.time,
    });
  };

  const shiftPickerMonth = (offset: number) => {
    setDatePickerState((current) => {
      if (!current) {
        return current;
      }

      const nextMonth = shiftMonth(current.viewMonth, offset);

      return {
        viewMonth: nextMonth,
        selectedDate: `${nextMonth}-01`,
        time: current.time,
      };
    });
  };

  const confirmDatePicker = () => {
    if (!datePickerState) {
      return;
    }

    setDraft((current) => ({
      ...current,
      selectedDate: datePickerState.selectedDate,
      time: datePickerState.time,
    }));
    setDatePickerState(null);
  };

  const submitDraft = async (keepOpen?: boolean) => {
    const displayEntry = buildLedgerEntryFromDraft(draft);
    if (!displayEntry || !draft.selectedSubcategory?.apiId || !activeCategory?.apiId) {
      return;
    }

    setIsSaving(true);
    const saved = await onSave(
      {
        amount: Number(formatAmountInput(draft.amountInput)),
        type: draft.mode,
        categoryId: activeCategory.apiId,
        subcategoryId: draft.selectedSubcategory.apiId,
        occurredAt: buildOccurredAt(draft.selectedDate, draft.time),
        note: draft.note,
        merchant: "",
        source: "manual",
        selectedDate: draft.selectedDate,
        displayEntry,
      },
      { keepOpen, selectedDate: draft.selectedDate },
    );
    setIsSaving(false);

    if (!saved) {
      return;
    }

    if (keepOpen) {
      setDraft((current) => ({
        ...buildDefaultDraft(categoriesByMode, current.selectedDate.slice(0, 7), current.selectedDate, current.mode),
        mode: current.mode,
        selectedDate: current.selectedDate,
        time: current.time,
        selectedCategoryId: current.selectedCategoryId,
      }));
      setDrawerOpen(false);
      setDatePickerState(null);
      return;
    }

    onClose();
  };

  return (
    <div className="manual-entry-overlay" role="dialog" aria-modal="true" aria-label="手工新增账单">
      <div className="manual-entry-sheet">
        <div className="manual-entry-topbar">
          <button type="button" className="manual-entry-close" aria-label="关闭新增账单" onClick={onClose}>
            <CloseIcon />
          </button>
          <div className="manual-entry-mode-tabs" role="tablist" aria-label="录入类型">
            {(["expense", "income", "transfer"] as ManualEntryMode[]).map((mode) => (
              <button
                key={mode}
                type="button"
                className={`manual-entry-mode-tab${draft.mode === mode ? " is-active" : ""}`}
                aria-pressed={draft.mode === mode}
                onClick={() => {
                  const nextCategories = getCategoriesForMode(categoriesByMode, mode);
                  setDraft((current) => ({
                    ...current,
                    mode,
                    selectedCategoryId: nextCategories[0]?.id ?? "",
                    selectedSubcategory: null,
                  }));
                  setDrawerOpen(false);
                }}
              >
                {mode === "expense" ? "支出" : mode === "income" ? "收入" : "转账"}
              </button>
            ))}
          </div>
          <div className="manual-entry-book-label">日常账本</div>
        </div>

        <div className="manual-entry-category-grid">
          {activeCategories.map((category) => (
            <button
              key={category.id}
              type="button"
              className={`manual-entry-category-button${draft.selectedCategoryId === category.id ? " is-active" : ""}`}
              onClick={() => selectCategory(category.id)}
              aria-label={category.label}
            >
              <span className="manual-entry-category-icon">{renderLedgerIcon(category.icon)}</span>
              <span>{category.label}</span>
            </button>
          ))}
        </div>

        <div className="manual-entry-quick-row">
          {["选择账户", "报销", "优惠", "图片"].map((item) => (
            <button key={item} type="button" className="manual-entry-quick-chip">
              {item}
            </button>
          ))}
        </div>

        <section className="manual-entry-amount-panel">
          <div className={`manual-entry-amount tone-${draft.mode === "income" ? "income" : draft.mode === "transfer" ? "neutral" : "expense"}`}>
            ¥{amountLabel}
          </div>
          <div className="manual-entry-meta-row">
            <button
              type="button"
              className="manual-entry-time-trigger"
              aria-label="打开日期时间选择"
              onClick={openDatePicker}
            >
              {formatDateTimeChipLabel(draft.selectedDate, draft.time)}
            </button>
            <input
              className="manual-entry-note-input"
              placeholder="点击填写备注"
              value={draft.note}
              onChange={(event) =>
                setDraft((current) => ({ ...current, note: event.target.value }))
              }
            />
          </div>
        </section>

        <div className="manual-entry-keypad">
          {["1", "2", "3", "4", "5", "6", "7", "8", "9", ".", "0"].map((value) => (
            <button
              key={value}
              type="button"
              className="manual-entry-key"
              aria-label={value === "." ? "digit-decimal" : `digit-${value}`}
              onClick={() =>
                setDraft((current) => ({
                  ...current,
                  amountInput: appendAmountInput(current.amountInput, value),
                }))
              }
            >
              {value}
            </button>
          ))}
          <button
            type="button"
            className="manual-entry-key manual-entry-key--icon"
            aria-label="digit-backspace"
            onClick={() =>
              setDraft((current) => ({
                ...current,
                amountInput: current.amountInput.slice(0, -1),
              }))
            }
          >
            <BackspaceIcon />
          </button>
          <button
            type="button"
            className="manual-entry-key manual-entry-key--secondary"
            disabled={!submitEnabled}
            onClick={() => void submitDraft(true)}
          >
            保存再记
          </button>
          <button
            type="button"
            className="manual-entry-key manual-entry-key--primary"
            disabled={!submitEnabled}
            onClick={() => void submitDraft(false)}
          >
            完成
          </button>
        </div>
        {!submitEnabled ? (
          <p className="manual-entry-submit-hint">请选择二级分类并填写金额后再保存</p>
        ) : null}

        {drawerOpen && activeCategory ? (
          <section className="manual-entry-drawer" aria-label={`${activeCategory.label}二级分类`}>
            <div className="manual-entry-drawer__header">
              <button type="button" className="manual-entry-drawer__close" onClick={() => setDrawerOpen(false)}>
                <CloseIcon />
              </button>
              <strong>{activeCategory.label}</strong>
              <span className="manual-entry-drawer__placeholder" />
            </div>
            <div className="manual-entry-drawer__list">
              {activeCategory.subcategories.map((subcategory) => (
                <button
                  key={subcategory.id}
                  type="button"
                  className="manual-entry-drawer__item"
                  onClick={() => selectSubcategory(subcategory)}
                  aria-label={subcategory.label}
                >
                  <span className="manual-entry-drawer__item-icon">
                    {renderLedgerIcon(subcategory.icon)}
                  </span>
                  <span>{subcategory.label}</span>
                  <ArrowRightIcon />
                </button>
              ))}
            </div>
          </section>
        ) : null}

        {datePickerState ? (
          <div className="manual-entry-date-picker-backdrop">
            <section
              className="manual-entry-date-picker"
              role="dialog"
              aria-modal="true"
              aria-label="选择日期时间"
            >
              <div className="manual-entry-date-picker__header">
                <div className="manual-entry-date-picker__month">
                  {formatMonthLabel(datePickerState.viewMonth)}
                </div>
                <div className="manual-entry-date-picker__nav">
                  <button
                    type="button"
                    className="manual-entry-date-picker__nav-button"
                    aria-label="上一个月"
                    onClick={() => shiftPickerMonth(-1)}
                  >
                    <ArrowLeftIcon />
                  </button>
                  <button
                    type="button"
                    className="manual-entry-date-picker__nav-button"
                    aria-label="下一个月"
                    onClick={() => shiftPickerMonth(1)}
                  >
                    <ArrowRightIcon />
                  </button>
                </div>
              </div>

              <div className="manual-entry-date-picker__weekdays">
                {PICKER_WEEKDAYS.map((weekday) => (
                  <span key={weekday}>{weekday}</span>
                ))}
              </div>

              <div className="manual-entry-date-picker__grid">
                {calendarDays.map((dateValue, index) =>
                  dateValue ? (
                    <button
                      key={dateValue}
                      type="button"
                      className={`manual-entry-date-picker__day${datePickerState.selectedDate === dateValue ? " is-selected" : ""}`}
                      aria-label={`选择 ${dateValue}`}
                      onClick={() =>
                        setDatePickerState((current) =>
                          current
                            ? {
                                ...current,
                                selectedDate: dateValue,
                              }
                            : current,
                        )
                      }
                    >
                      {Number(dateValue.slice(-2))}
                    </button>
                  ) : (
                    <span
                      key={`empty-${index}`}
                      className="manual-entry-date-picker__day manual-entry-date-picker__day--empty"
                      aria-hidden="true"
                    />
                  ),
                )}
              </div>

              <div className="manual-entry-date-picker__time-row">
                <span>时间</span>
                <label className="manual-entry-date-picker__time-pill">
                  <input
                    type="time"
                    aria-label="选择记账时间"
                    className="manual-entry-date-picker__time-input"
                    value={datePickerState.time}
                    onChange={(event) =>
                      setDatePickerState((current) =>
                        current
                          ? {
                              ...current,
                              time: event.target.value,
                            }
                          : current,
                      )
                    }
                  />
                  <span>{datePickerState.time}</span>
                </label>
              </div>

              <div className="manual-entry-date-picker__actions">
                <button
                  type="button"
                  className="manual-entry-date-picker__action manual-entry-date-picker__action--secondary"
                  onClick={() => setDatePickerState(null)}
                >
                  取消
                </button>
                <button
                  type="button"
                  className="manual-entry-date-picker__action manual-entry-date-picker__action--primary"
                  aria-label="确定日期时间"
                  onClick={confirmDatePicker}
                >
                  确定
                </button>
              </div>
            </section>
          </div>
        ) : null}
      </div>
    </div>
  );
}

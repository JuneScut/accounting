export type MobileTabId = "ledger" | "assets" | "stats";

export type MobileNavItem = {
  id: MobileTabId;
  href: string;
  label: string;
  icon: "ledger" | "stack" | "stats";
};

export type ManualEntryMode = "expense" | "income" | "transfer";
export type TransactionType = ManualEntryMode | "refund";

export type ApiCategory = {
  id: number;
  name: string;
  type: TransactionType;
  parentId?: number;
  sortOrder: number;
  isActive: boolean;
};

export type ApiTransaction = {
  id: number;
  amount: number;
  type: TransactionType;
  categoryId: number;
  subcategoryId?: number;
  occurredAt: string;
  note: string;
  merchant: string;
  source: string;
  status: string;
};

export type SummaryMetricTone = "expense" | "income" | "refund" | "neutral";

export type LedgerSummaryMetric = {
  label: string;
  value: string;
  tone: SummaryMetricTone;
};

export type LedgerSummary = {
  eyebrow: string;
  amount: string;
  supporting: {
    label: string;
    value: string;
  }[];
  metrics: LedgerSummaryMetric[];
};

export type LedgerIcon =
  | "shirt"
  | "gift"
  | "bottle"
  | "phone"
  | "fruit"
  | "dots"
  | "bag";

export type LedgerEntry = {
  id: string;
  transactionId?: number;
  category: string;
  time: string;
  amount: string;
  amountValue?: number;
  transactionType?: TransactionType;
  tone: SummaryMetricTone;
  icon: LedgerIcon;
  note?: string;
};

export type LedgerDayGroup = {
  dateLabel: string;
  weekdayLabel: string;
  totalExpense: string;
  entries: LedgerEntry[];
};

export type MobileLedgerData = {
  title: string;
  monthLabel: string;
  summary: LedgerSummary;
  groupedEntries: LedgerDayGroup[];
};

export type CalendarDay = {
  id: string;
  day: number;
  expense: string;
  income: string;
  lunarLabel: string;
  isCurrentMonth: boolean;
};

export type MobileCalendarData = {
  title: string;
  monthLabel: string;
  weekdays: string[];
  days: CalendarDay[];
  emptyStateLabel: string;
};

export type StatsMetric = {
  label: string;
  value: string;
};

export type StatsSection = {
  title: string;
  icon: "coins" | "ledger" | "swap" | "trend" | "pie";
  metrics: StatsMetric[];
};

export type TrendPoint = {
  label: string;
  value: number;
};

export type CategoryBreakdownItem = {
  name: string;
  percent: string;
  amount: string;
  count: string;
  color: string;
};

export type MonthlySummaryRow = {
  label: string;
  expense: string;
  income: string;
  balance: string;
};

export type MobileStatsData = {
  title: string;
  monthLabel: string;
  timeRanges: string[];
  activeRange: string;
  summarySections: StatsSection[];
  trendSeries: TrendPoint[];
  categoryBreakdown: CategoryBreakdownItem[];
  monthlyTable: MonthlySummaryRow[];
};

export type AssetPlaceholder = {
  title: string;
  description: string;
};

export type MobileAssetsData = {
  title: string;
  description: string;
  placeholders: AssetPlaceholder[];
};

export type ManualEntrySubcategory = {
  id: string;
  apiId?: number;
  parentApiId?: number;
  label: string;
  icon: LedgerIcon;
};

export type ManualEntryCategory = {
  id: string;
  apiId?: number;
  label: string;
  icon: LedgerIcon;
  subcategories: ManualEntrySubcategory[];
};

export type ManualEntryCategoryMap = Record<ManualEntryMode, ManualEntryCategory[]>;

export type ManualEntrySubmitPayload = {
  amount: number;
  type: ManualEntryMode;
  categoryId: number;
  subcategoryId?: number;
  occurredAt: string;
  note: string;
  merchant: string;
  source: "manual";
  selectedDate: string;
  displayEntry: Omit<LedgerEntry, "id">;
};

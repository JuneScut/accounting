import { formatMonthLabel } from "./month";
import {
  formatBalanceCurrency,
  formatCurrency,
  getIconForLabel,
  parseUtcParts,
} from "./ledger-data";
import type {
  ApiCategory,
  ApiTransaction,
  CalendarDay,
  CategoryBreakdownItem,
  MobileAssetsData,
  MobileCalendarData,
  MobileStatsData,
  MonthlySummaryRow,
  TrendPoint,
} from "./types";

const BREAKDOWN_COLORS = ["#e38e82", "#efb168", "#f0cb68", "#78b9dd", "#8aa0f8", "#70c3a8"];
const WEEKDAYS = ["周日", "周一", "周二", "周三", "周四", "周五", "周六"];

function getMonthlyTransactions(month: string, transactions: ApiTransaction[]) {
  return (Array.isArray(transactions) ? transactions : [])
    .filter((transaction) => transaction.occurredAt.startsWith(month))
    .sort((left, right) => parseUtcParts(left.occurredAt).timestamp - parseUtcParts(right.occurredAt).timestamp);
}

function buildEmptyCalendarDays(month: string): CalendarDay[] {
  const [year, monthValue] = month.split("-").map(Number);
  const firstDay = new Date(Date.UTC(year, monthValue - 1, 1));
  const firstWeekday = firstDay.getUTCDay();
  const daysInMonth = new Date(Date.UTC(year, monthValue, 0)).getUTCDate();
  const daysInPreviousMonth = new Date(Date.UTC(year, monthValue - 1, 0)).getUTCDate();
  const totalCells = Math.ceil((firstWeekday + daysInMonth) / 7) * 7;

  return Array.from({ length: totalCells }, (_, index) => {
    const dayNumber = index - firstWeekday + 1;

    if (dayNumber < 1) {
      return {
        id: `${month}-prev-${index}`,
        day: daysInPreviousMonth + dayNumber,
        expense: "",
        income: "",
        lunarLabel: "",
        isCurrentMonth: false,
      };
    }

    if (dayNumber > daysInMonth) {
      return {
        id: `${month}-next-${index}`,
        day: dayNumber - daysInMonth,
        expense: "",
        income: "",
        lunarLabel: "",
        isCurrentMonth: false,
      };
    }

    return {
      id: `${month}-${dayNumber}`,
      day: dayNumber,
      expense: "",
      income: "",
      lunarLabel: "",
      isCurrentMonth: true,
    };
  });
}

export function buildMobileCalendarData(
  month: string,
  transactions: ApiTransaction[],
): MobileCalendarData {
  const totalsByDay = new Map<number, { expense: number; income: number }>();

  for (const transaction of getMonthlyTransactions(month, transactions)) {
    const parts = parseUtcParts(transaction.occurredAt);
    const current = totalsByDay.get(parts.day) ?? { expense: 0, income: 0 };
    if (transaction.type === "expense") {
      current.expense += transaction.amount;
    } else if (transaction.type === "income" || transaction.type === "refund") {
      current.income += transaction.amount;
    }
    totalsByDay.set(parts.day, current);
  }

  return {
    title: "日常账本",
    monthLabel: formatMonthLabel(month, { paddedMonth: true }),
    weekdays: WEEKDAYS,
    days: buildEmptyCalendarDays(month).map((day) => {
      if (!day.isCurrentMonth) {
        return day;
      }

      const totals = totalsByDay.get(day.day);
      return {
        ...day,
        expense: totals?.expense ? `-${totals.expense.toFixed(2)}` : "",
        income: totals?.income ? `+${totals.income.toFixed(2)}` : "",
      };
    }),
    emptyStateLabel: totalsByDay.size > 0 ? "" : "暂无数据",
  };
}

function getCategoryName(categoriesById: Map<number, ApiCategory>, transaction: ApiTransaction) {
  const category =
    (transaction.subcategoryId ? categoriesById.get(transaction.subcategoryId) : undefined) ??
    categoriesById.get(transaction.categoryId);

  return category?.name.split("-")[0] ?? "未分类";
}

export function buildMobileStatsData(
  month: string,
  categories: ApiCategory[],
  transactions: ApiTransaction[],
): MobileStatsData {
  const monthlyTransactions = getMonthlyTransactions(month, transactions);
  const categoriesById = new Map((Array.isArray(categories) ? categories : []).map((category) => [category.id, category]));
  const dailyTotals = new Map<number, { expense: number; income: number }>();
  const categoryTotals = new Map<string, { amount: number; count: number }>();
  let expenseTotal = 0;
  let incomeTotal = 0;
  let refundTotal = 0;
  let transferTotal = 0;

  for (const transaction of monthlyTransactions) {
    const parts = parseUtcParts(transaction.occurredAt);
    const daily = dailyTotals.get(parts.day) ?? { expense: 0, income: 0 };

    if (transaction.type === "expense") {
      expenseTotal += transaction.amount;
      daily.expense += transaction.amount;

      const categoryName = getCategoryName(categoriesById, transaction);
      const current = categoryTotals.get(categoryName) ?? { amount: 0, count: 0 };
      categoryTotals.set(categoryName, {
        amount: current.amount + transaction.amount,
        count: current.count + 1,
      });
    } else if (transaction.type === "income") {
      incomeTotal += transaction.amount;
      daily.income += transaction.amount;
    } else if (transaction.type === "refund") {
      refundTotal += transaction.amount;
      daily.income += transaction.amount;
    } else if (transaction.type === "transfer") {
      transferTotal += transaction.amount;
    }

    dailyTotals.set(parts.day, daily);
  }

  const balance = incomeTotal + refundTotal - expenseTotal;
  const dayCount = Math.max(1, dailyTotals.size);
  const trendSeries: TrendPoint[] = [...dailyTotals.entries()].map(([day, total]) => ({
    label: `${Number(month.slice(5, 7))}-${day}`,
    value: Number((total.income - total.expense).toFixed(2)),
  }));
  const categoryBreakdown: CategoryBreakdownItem[] = [...categoryTotals.entries()]
    .sort((left, right) => right[1].amount - left[1].amount)
    .slice(0, 6)
    .map(([name, total], index) => ({
      name,
      percent: expenseTotal ? `${((total.amount / expenseTotal) * 100).toFixed(2)}%` : "0.00%",
      amount: formatCurrency(total.amount),
      count: `${total.count}笔`,
      color: BREAKDOWN_COLORS[index % BREAKDOWN_COLORS.length],
    }));

  const monthlyRows: MonthlySummaryRow[] = [
    {
      label: "总计",
      expense: formatCurrency(expenseTotal),
      income: formatCurrency(incomeTotal + refundTotal),
      balance: formatBalanceCurrency(balance),
    },
    {
      label: "日均",
      expense: formatCurrency(expenseTotal / dayCount),
      income: formatCurrency((incomeTotal + refundTotal) / dayCount),
      balance: formatBalanceCurrency(balance / dayCount),
    },
    ...[...dailyTotals.entries()]
      .sort((left, right) => right[0] - left[0])
      .map(([day, total]) => ({
        label: `${Number(month.slice(5, 7))}-${day}`,
        expense: formatCurrency(total.expense),
        income: formatCurrency(total.income),
        balance: formatBalanceCurrency(total.income - total.expense),
      })),
  ];

  return {
    title: "统计",
    monthLabel: formatMonthLabel(month),
    timeRanges: ["周", "月", "年", "全部", "范围"],
    activeRange: "月",
    summarySections: [
      {
        title: "收支统计",
        icon: "coins",
        metrics: [
          { label: "支出", value: formatCurrency(expenseTotal) },
          { label: "收入", value: formatCurrency(incomeTotal) },
          { label: "结余", value: formatBalanceCurrency(balance) },
          { label: "日均支出", value: formatCurrency(expenseTotal / dayCount) },
        ],
      },
      {
        title: "报销统计",
        icon: "ledger",
        metrics: [
          { label: "待报销", value: formatCurrency(0) },
          { label: "报销入账", value: formatCurrency(refundTotal) },
        ],
      },
      {
        title: "流转统计",
        icon: "swap",
        metrics: [
          { label: "还款", value: formatCurrency(0) },
          { label: "收款", value: formatCurrency(transferTotal) },
        ],
      },
    ],
    trendSeries,
    categoryBreakdown,
    monthlyTable: monthlyRows,
  };
}

export function buildMobileAssetsData(): MobileAssetsData {
  return {
    title: "资产",
    description: "资产视图即将上线，后续会接入账户、负债与净资产追踪。",
    placeholders: [
      { title: "账户总览", description: "按账户查看余额、可用额度与资金流向。" },
      { title: "负债追踪", description: "查看信用卡、借款与还款提醒。" },
      { title: "净资产趋势", description: "用时间轴追踪净资产与现金流变化。" },
    ],
  };
}

export { getIconForLabel };

import type { ApiCategory, ApiTransaction } from "./api";
import { formatMonthLabel } from "./month";
import type {
  LedgerDayGroup,
  LedgerEntry,
  LedgerIcon,
  ManualEntryCategory,
  ManualEntryCategoryMap,
  ManualEntryMode,
  MobileLedgerData,
  SummaryMetricTone,
} from "./types";

const CURRENCY_FORMATTER = new Intl.NumberFormat("zh-CN", {
  minimumFractionDigits: 2,
  maximumFractionDigits: 2,
});

const WEEKDAY_LABELS = ["星期日", "星期一", "星期二", "星期三", "星期四", "星期五", "星期六"];

const CATEGORY_ICON_MAP: Record<string, LedgerIcon> = {
  餐饮: "fruit",
  购物: "bag",
  服饰: "shirt",
  日用: "bottle",
  数码: "phone",
  美妆: "bottle",
  交通: "phone",
  人情: "gift",
  医疗: "phone",
  运动: "shirt",
  学习: "gift",
  办公: "bag",
  工资: "bag",
  奖金: "gift",
  红包: "gift",
  报销入账: "bottle",
  转账收入: "phone",
  理财收益: "bottle",
  副业: "shirt",
  其他收入: "dots",
  账户互转: "phone",
  还款: "gift",
  收款: "bag",
  备用金: "bottle",
};

const PLACEHOLDER_CATEGORY_MAP: Record<ManualEntryMode, Array<{ label: string; subcategories: string[] }>> = {
  expense: [
    { label: "餐饮", subcategories: ["餐饮", "餐饮-三餐", "餐饮-零食", "餐饮-水果", "餐饮-买菜", "餐饮-奶茶", "餐饮-咖啡"] },
    { label: "购物", subcategories: ["购物-日常", "购物-家居", "购物-网购"] },
    { label: "服饰", subcategories: ["服饰-上衣", "服饰-鞋靴", "服饰-配件"] },
    { label: "日用", subcategories: ["日用-清洁", "日用-纸品", "日用-收纳"] },
    { label: "数码", subcategories: ["数码-配件", "数码-设备"] },
    { label: "美妆", subcategories: ["美妆-护肤", "美妆-彩妆"] },
    { label: "交通", subcategories: ["交通-地铁", "交通-打车", "交通-油费"] },
    { label: "人情", subcategories: ["人情-礼物", "人情-请客", "人情-红包"] },
    { label: "医疗", subcategories: ["医疗-门诊", "医疗-药品"] },
    { label: "运动", subcategories: ["运动-健身", "运动-装备"] },
    { label: "学习", subcategories: ["学习-书籍", "学习-课程"] },
    { label: "办公", subcategories: ["办公-文具", "办公-服务"] },
  ],
  income: [
    { label: "工资", subcategories: ["工资-基本工资", "工资-绩效", "工资-补贴"] },
    { label: "奖金", subcategories: ["奖金-年终奖", "奖金-项目奖", "奖金-提成"] },
    { label: "红包", subcategories: ["红包-微信红包", "红包-支付宝红包", "红包-礼金"] },
    { label: "报销入账", subcategories: ["报销入账-差旅报销", "报销入账-办公报销", "报销入账-餐饮报销"] },
    { label: "转账收入", subcategories: ["转账收入-他人转入", "转账收入-收款到账"] },
    { label: "理财收益", subcategories: ["理财收益-利息", "理财收益-基金收益", "理财收益-分红"] },
    { label: "副业", subcategories: ["副业-接单", "副业-兼职"] },
    { label: "其他收入", subcategories: ["其他收入-奖励", "其他收入-退款返还", "其他收入-意外收入"] },
  ],
  transfer: [
    { label: "账户互转", subcategories: ["账户互转-银行卡", "账户互转-钱包", "账户互转-平台账户"] },
    { label: "还款", subcategories: ["还款-信用卡", "还款-花呗", "还款-借款"] },
    { label: "收款", subcategories: ["收款-个人往来", "收款-业务回款"] },
    { label: "备用金", subcategories: ["备用金-公司垫付", "备用金-个人垫付"] },
  ],
};

function formatCurrency(amount: number) {
  return `¥${CURRENCY_FORMATTER.format(amount)}`;
}

function formatBalanceCurrency(amount: number) {
  if (amount < 0) {
    return `-¥${CURRENCY_FORMATTER.format(Math.abs(amount))}`;
  }

  return formatCurrency(amount);
}

function formatEntryAmount(amount: number, type: ApiTransaction["type"]) {
  if (type === "expense") {
    return `-¥${CURRENCY_FORMATTER.format(amount)}`;
  }
  if (type === "income" || type === "refund") {
    return `+¥${CURRENCY_FORMATTER.format(amount)}`;
  }

  return formatCurrency(amount);
}

function getTone(type: ApiTransaction["type"]): SummaryMetricTone {
  if (type === "transfer") {
    return "neutral";
  }

  return type;
}

function parseUtcParts(occurredAt: string) {
  const [datePart, timePartWithZone = "00:00:00"] = occurredAt.split("T");
  const [year, month, day] = datePart.split("-").map(Number);
  const [hours, minutes] = timePartWithZone.replace("Z", "").split(":").map(Number);

  return {
    year,
    month,
    day,
    hours,
    minutes,
    timestamp: Date.UTC(year, month - 1, day, hours, minutes),
  };
}

function getIconForLabel(label: string): LedgerIcon {
  const rootLabel = label.split("-")[0] ?? label;
  return CATEGORY_ICON_MAP[label] ?? CATEGORY_ICON_MAP[rootLabel] ?? "dots";
}

function sortCategories(categories: ApiCategory[]) {
  return [...categories].sort((left, right) => {
    if (left.sortOrder !== right.sortOrder) {
      return left.sortOrder - right.sortOrder;
    }

    return left.id - right.id;
  });
}

function createEmptyCategoryMap(): ManualEntryCategoryMap {
  return {
    expense: [],
    income: [],
    transfer: [],
  };
}

export function buildManualEntryCategories(categories: ApiCategory[]): ManualEntryCategoryMap {
  const safeCategories = Array.isArray(categories) ? categories : [];
  const apiCategoriesByKey = new Map(
    safeCategories
      .filter((category) => category.isActive)
      .map((category) => [`${category.type}:${category.name}`, category] as const),
  );

  const mapped = createEmptyCategoryMap();

  (Object.keys(PLACEHOLDER_CATEGORY_MAP) as ManualEntryMode[]).forEach((mode) => {
    mapped[mode] = PLACEHOLDER_CATEGORY_MAP[mode].map((placeholder, rootIndex) => {
      const apiRoot = apiCategoriesByKey.get(`${mode}:${placeholder.label}`);

      return {
        id: `category-${mode}-${rootIndex}`,
        apiId: apiRoot?.id,
        label: placeholder.label,
        icon: getIconForLabel(placeholder.label),
        subcategories: placeholder.subcategories.map((subcategoryLabel, subcategoryIndex) => {
          const apiSubcategory = apiCategoriesByKey.get(`${mode}:${subcategoryLabel}`);

          return {
            id: `subcategory-${mode}-${rootIndex}-${subcategoryIndex}`,
            apiId: apiSubcategory?.id,
            parentApiId: apiRoot?.id,
            label: subcategoryLabel,
            icon: getIconForLabel(subcategoryLabel),
          };
        }),
      };
    });
  });

  return mapped;
}

function buildEntry(
  transaction: ApiTransaction,
  categoriesById: Map<number, ApiCategory>,
): LedgerEntry {
  const category =
    (transaction.subcategoryId ? categoriesById.get(transaction.subcategoryId) : undefined) ??
    categoriesById.get(transaction.categoryId);
  const parts = parseUtcParts(transaction.occurredAt);

  return {
    id: `transaction-${transaction.id}`,
    transactionId: transaction.id,
    category: category?.name ?? "未分类",
    time:
      transaction.source === "pdf_import" && parts.hours === 0 && parts.minutes === 0
        ? "流水导入"
        : `${`${parts.hours}`.padStart(2, "0")}:${`${parts.minutes}`.padStart(2, "0")}`,
    amount: formatEntryAmount(transaction.amount, transaction.type),
    amountValue: transaction.amount,
    transactionType: transaction.type,
    tone: getTone(transaction.type),
    icon: getIconForLabel(category?.name ?? "未分类"),
    note: transaction.note || undefined,
  };
}

export function buildMobileLedgerData(
  monthParam: string,
  categories: ApiCategory[],
  transactions: ApiTransaction[],
): MobileLedgerData {
  const [year] = monthParam.split("-").map(Number);
  const safeCategories = Array.isArray(categories) ? categories : [];
  const safeTransactions = Array.isArray(transactions) ? transactions : [];
  const categoriesById = new Map(safeCategories.map((category) => [category.id, category]));
  const monthlyTransactions = [...safeTransactions]
    .filter((transaction) => transaction.occurredAt.startsWith(monthParam))
    .sort((left, right) => parseUtcParts(right.occurredAt).timestamp - parseUtcParts(left.occurredAt).timestamp);

  let expenseTotal = 0;
  let incomeTotal = 0;
  let refundTotal = 0;
  const groups = new Map<string, LedgerDayGroup>();

  for (const transaction of monthlyTransactions) {
    if (transaction.type === "expense") {
      expenseTotal += transaction.amount;
    } else if (transaction.type === "income") {
      incomeTotal += transaction.amount;
    } else if (transaction.type === "refund") {
      refundTotal += transaction.amount;
    }

    const parts = parseUtcParts(transaction.occurredAt);
    const dateKey = `${`${parts.month}`.padStart(2, "0")}/${`${parts.day}`.padStart(2, "0")}`;
    const group = groups.get(dateKey) ?? {
      dateLabel: dateKey,
      weekdayLabel: WEEKDAY_LABELS[new Date(parts.timestamp).getUTCDay()],
      totalExpense: "¥0.00",
      entries: [],
    };

    group.entries.push(buildEntry(transaction, categoriesById));
    if (transaction.type === "expense") {
      const currentExpense = Number(group.totalExpense.replace(/[^\d.]/g, "")) || 0;
      group.totalExpense = formatCurrency(currentExpense + transaction.amount);
    }
    groups.set(dateKey, group);
  }

  const balance = incomeTotal + refundTotal - expenseTotal;
  const groupedEntries = [...groups.values()].sort((left, right) => {
    const [leftMonth, leftDay] = left.dateLabel.split("/").map(Number);
    const [rightMonth, rightDay] = right.dateLabel.split("/").map(Number);

    return Date.UTC(year, rightMonth - 1, rightDay) - Date.UTC(year, leftMonth - 1, leftDay);
  });

  return {
    title: "日常账本",
    monthLabel: formatMonthLabel(monthParam),
    summary: {
      eyebrow: "本月结余",
      amount: formatBalanceCurrency(balance),
      supporting: [
        { label: "收入笔数", value: `${monthlyTransactions.filter((item) => item.type === "income").length} 笔` },
        { label: "支出笔数", value: `${monthlyTransactions.filter((item) => item.type === "expense").length} 笔` },
      ],
      metrics: [
        { label: "本月支出", value: formatCurrency(expenseTotal), tone: "expense" },
        { label: "本月收入", value: formatCurrency(incomeTotal), tone: "income" },
        { label: "退款", value: formatCurrency(refundTotal), tone: "refund" },
      ],
    },
    groupedEntries,
  };
}

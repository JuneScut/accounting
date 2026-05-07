const { formatMonthLabel } = require("./month");

const WEEKDAY_LABELS = ["星期日", "星期一", "星期二", "星期三", "星期四", "星期五", "星期六"];
const CALENDAR_WEEKDAYS = ["周日", "周一", "周二", "周三", "周四", "周五", "周六"];
const BREAKDOWN_COLORS = ["#e38e82", "#efb168", "#f0cb68", "#78b9dd", "#8aa0f8", "#70c3a8"];

const CATEGORY_ICON_MAP = {
  "餐饮": "fruit",
  "购物": "bag",
  "服饰": "shirt",
  "日用": "bottle",
  "数码": "phone",
  "美妆": "bottle",
  "交通": "phone",
  "人情": "gift",
  "医疗": "phone",
  "运动": "shirt",
  "学习": "gift",
  "办公": "bag",
  "工资": "bag",
  "奖金": "gift",
  "红包": "gift",
  "报销入账": "bottle",
  "转账收入": "phone",
  "理财收益": "bottle",
  "副业": "shirt",
  "其他收入": "dots",
  "账户互转": "phone",
  "还款": "gift",
  "收款": "bag",
  "备用金": "bottle"
};

const CATEGORY_TEMPLATE = {
  expense: [
    ["餐饮", ["餐饮", "餐饮-三餐", "餐饮-零食", "餐饮-水果", "餐饮-买菜", "餐饮-奶茶", "餐饮-咖啡"]],
    ["购物", ["购物-日常", "购物-家居", "购物-网购"]],
    ["服饰", ["服饰-上衣", "服饰-鞋靴", "服饰-配件"]],
    ["日用", ["日用-清洁", "日用-纸品", "日用-收纳"]],
    ["交通", ["交通-地铁", "交通-打车", "交通-油费"]]
  ],
  income: [
    ["工资", ["工资-基本工资", "工资-绩效", "工资-补贴"]],
    ["奖金", ["奖金-年终奖", "奖金-项目奖", "奖金-提成"]],
    ["红包", ["红包-微信红包", "红包-支付宝红包", "红包-礼金"]],
    ["副业", ["副业-接单", "副业-兼职"]]
  ],
  transfer: [
    ["账户互转", ["账户互转-银行卡", "账户互转-钱包", "账户互转-平台账户"]],
    ["还款", ["还款-信用卡", "还款-花呗", "还款-借款"]],
    ["收款", ["收款-个人往来", "收款-业务回款"]]
  ]
};

function formatCurrency(amount) {
  return `¥${Number(amount || 0).toFixed(2)}`;
}

function formatBalance(amount) {
  if (amount < 0) {
    return `-¥${Math.abs(amount).toFixed(2)}`;
  }
  return formatCurrency(amount);
}

function parseUtcParts(occurredAt) {
  const [datePart, timePartWithZone = "00:00:00"] = String(occurredAt || "").split("T");
  const [year, month, day] = datePart.split("-").map(Number);
  const [hours, minutes] = timePartWithZone.replace("Z", "").split(":").map(Number);
  return {
    year,
    month,
    day,
    hours: hours || 0,
    minutes: minutes || 0,
    timestamp: Date.UTC(year, month - 1, day, hours || 0, minutes || 0)
  };
}

function getIconForLabel(label) {
  const rootLabel = String(label || "").split("-")[0];
  return CATEGORY_ICON_MAP[label] || CATEGORY_ICON_MAP[rootLabel] || "dots";
}

function getTone(type) {
  if (type === "transfer") {
    return "neutral";
  }
  return type;
}

function formatEntryAmount(amount, type) {
  if (type === "expense") {
    return `-${formatCurrency(amount)}`;
  }
  if (type === "income" || type === "refund") {
    return `+${formatCurrency(amount)}`;
  }
  return formatCurrency(amount);
}

function buildCategoryMaps(categories) {
  const active = Array.isArray(categories) ? categories.filter((category) => category.isActive) : [];
  const byId = {};
  const byKey = {};
  active.forEach((category) => {
    byId[category.id] = category;
    byKey[`${category.type}:${category.name}`] = category;
  });
  return { byId, byKey };
}

function buildManualEntryCategories(categories) {
  const { byKey } = buildCategoryMaps(categories);
  return Object.keys(CATEGORY_TEMPLATE).reduce((result, mode) => {
    result[mode] = CATEGORY_TEMPLATE[mode].map(([label, subcategories], rootIndex) => {
      const root = byKey[`${mode}:${label}`];
      return {
        id: `category-${mode}-${rootIndex}`,
        apiId: root && root.id,
        label,
        icon: getIconForLabel(label),
        subcategories: subcategories.map((subcategoryLabel, subcategoryIndex) => {
          const subcategory = byKey[`${mode}:${subcategoryLabel}`];
          return {
            id: `subcategory-${mode}-${rootIndex}-${subcategoryIndex}`,
            apiId: subcategory && subcategory.id,
            parentApiId: root && root.id,
            label: subcategoryLabel,
            icon: getIconForLabel(subcategoryLabel)
          };
        })
      };
    });
    return result;
  }, {});
}

function buildEntry(transaction, categoriesById) {
  const category = (transaction.subcategoryId && categoriesById[transaction.subcategoryId]) || categoriesById[transaction.categoryId];
  const parts = parseUtcParts(transaction.occurredAt);
  const categoryName = category ? category.name : "未分类";
  return {
    id: `transaction-${transaction.id}`,
    transactionId: transaction.id,
    category: categoryName,
    initial: categoryName.slice(0, 1),
    time: transaction.source === "pdf_import" && parts.hours === 0 && parts.minutes === 0
      ? "流水导入"
      : `${String(parts.hours).padStart(2, "0")}:${String(parts.minutes).padStart(2, "0")}`,
    amount: formatEntryAmount(transaction.amount, transaction.type),
    amountValue: transaction.amount,
    transactionType: transaction.type,
    tone: getTone(transaction.type),
    icon: getIconForLabel(categoryName),
    note: transaction.note || "",
    meta: transaction.note ? `${transaction.note}` : ""
  };
}

function getMonthlyTransactions(month, transactions) {
  return (Array.isArray(transactions) ? transactions : [])
    .filter((transaction) => String(transaction.occurredAt || "").startsWith(month))
    .sort((left, right) => parseUtcParts(right.occurredAt).timestamp - parseUtcParts(left.occurredAt).timestamp);
}

function buildMobileLedgerData(month, categories, transactions) {
  const { byId } = buildCategoryMaps(categories);
  const monthlyTransactions = getMonthlyTransactions(month, transactions);
  let expenseTotal = 0;
  let incomeTotal = 0;
  let refundTotal = 0;
  const groupsByDate = {};

  monthlyTransactions.forEach((transaction) => {
    if (transaction.type === "expense") {
      expenseTotal += Number(transaction.amount);
    } else if (transaction.type === "income") {
      incomeTotal += Number(transaction.amount);
    } else if (transaction.type === "refund") {
      refundTotal += Number(transaction.amount);
    }

    const parts = parseUtcParts(transaction.occurredAt);
    const dateLabel = `${String(parts.month).padStart(2, "0")}/${String(parts.day).padStart(2, "0")}`;
    const group = groupsByDate[dateLabel] || {
      dateLabel,
      weekdayLabel: WEEKDAY_LABELS[new Date(parts.timestamp).getUTCDay()],
      totalExpenseValue: 0,
      totalExpense: "¥0.00",
      entries: []
    };
    group.entries.push(buildEntry(transaction, byId));
    if (transaction.type === "expense") {
      group.totalExpenseValue += Number(transaction.amount);
      group.totalExpense = formatCurrency(group.totalExpenseValue);
    }
    groupsByDate[dateLabel] = group;
  });

  const balance = incomeTotal + refundTotal - expenseTotal;
  return {
    title: "日常账本",
    monthLabel: formatMonthLabel(month),
    summary: {
      eyebrow: "本月结余",
      amount: formatBalance(balance),
      supporting: [
        { label: "收入笔数", value: `${monthlyTransactions.filter((item) => item.type === "income").length} 笔` },
        { label: "支出笔数", value: `${monthlyTransactions.filter((item) => item.type === "expense").length} 笔` }
      ],
      metrics: [
        { label: "本月支出", value: formatCurrency(expenseTotal), tone: "expense" },
        { label: "本月收入", value: formatCurrency(incomeTotal), tone: "income" },
        { label: "退款", value: formatCurrency(refundTotal), tone: "refund" }
      ]
    },
    groupedEntries: Object.values(groupsByDate)
  };
}

function buildCalendarDays(month) {
  const [year, monthValue] = month.split("-").map(Number);
  const firstWeekday = new Date(Date.UTC(year, monthValue - 1, 1)).getUTCDay();
  const daysInMonth = new Date(Date.UTC(year, monthValue, 0)).getUTCDate();
  const daysInPreviousMonth = new Date(Date.UTC(year, monthValue - 1, 0)).getUTCDate();
  const totalCells = Math.ceil((firstWeekday + daysInMonth) / 7) * 7;
  return Array.from({ length: totalCells }, (_, index) => {
    const dayNumber = index - firstWeekday + 1;
    if (dayNumber < 1) {
      return { id: `${month}-prev-${index}`, day: daysInPreviousMonth + dayNumber, expense: "", income: "", isCurrentMonth: false };
    }
    if (dayNumber > daysInMonth) {
      return { id: `${month}-next-${index}`, day: dayNumber - daysInMonth, expense: "", income: "", isCurrentMonth: false };
    }
    return { id: `${month}-${dayNumber}`, day: dayNumber, expense: "", income: "", isCurrentMonth: true };
  });
}

function buildMobileCalendarData(month, transactions) {
  const totalsByDay = {};
  getMonthlyTransactions(month, transactions).forEach((transaction) => {
    const parts = parseUtcParts(transaction.occurredAt);
    const current = totalsByDay[parts.day] || { expense: 0, income: 0 };
    if (transaction.type === "expense") {
      current.expense += Number(transaction.amount);
    } else if (transaction.type === "income" || transaction.type === "refund") {
      current.income += Number(transaction.amount);
    }
    totalsByDay[parts.day] = current;
  });
  return {
    title: "日常账本",
    monthLabel: formatMonthLabel(month, { paddedMonth: true }),
    weekdays: CALENDAR_WEEKDAYS,
    days: buildCalendarDays(month).map((day) => {
      const totals = day.isCurrentMonth ? totalsByDay[day.day] : null;
      return {
        ...day,
        expense: totals && totals.expense ? `-${totals.expense.toFixed(2)}` : "",
        income: totals && totals.income ? `+${totals.income.toFixed(2)}` : ""
      };
    }),
    emptyStateLabel: Object.keys(totalsByDay).length ? "" : "暂无数据"
  };
}

function getCategoryRoot(categoriesById, transaction) {
  const category = (transaction.subcategoryId && categoriesById[transaction.subcategoryId]) || categoriesById[transaction.categoryId];
  return category ? category.name.split("-")[0] : "未分类";
}

function buildMobileStatsData(month, categories, transactions) {
  const { byId } = buildCategoryMaps(categories);
  const monthlyTransactions = getMonthlyTransactions(month, transactions).reverse();
  const dailyTotals = {};
  const categoryTotals = {};
  let expenseTotal = 0;
  let incomeTotal = 0;
  let refundTotal = 0;
  let transferTotal = 0;

  monthlyTransactions.forEach((transaction) => {
    const parts = parseUtcParts(transaction.occurredAt);
    const daily = dailyTotals[parts.day] || { expense: 0, income: 0 };
    if (transaction.type === "expense") {
      expenseTotal += Number(transaction.amount);
      daily.expense += Number(transaction.amount);
      const categoryName = getCategoryRoot(byId, transaction);
      const current = categoryTotals[categoryName] || { amount: 0, count: 0 };
      categoryTotals[categoryName] = { amount: current.amount + Number(transaction.amount), count: current.count + 1 };
    } else if (transaction.type === "income") {
      incomeTotal += Number(transaction.amount);
      daily.income += Number(transaction.amount);
    } else if (transaction.type === "refund") {
      refundTotal += Number(transaction.amount);
      daily.income += Number(transaction.amount);
    } else if (transaction.type === "transfer") {
      transferTotal += Number(transaction.amount);
    }
    dailyTotals[parts.day] = daily;
  });

  const balance = incomeTotal + refundTotal - expenseTotal;
  const dayCount = Math.max(1, Object.keys(dailyTotals).length);
  const monthNumber = Number(month.slice(5, 7));
  const breakdown = Object.keys(categoryTotals)
    .sort((left, right) => categoryTotals[right].amount - categoryTotals[left].amount)
    .slice(0, 6)
    .map((name, index) => ({
      name,
      percent: expenseTotal ? `${((categoryTotals[name].amount / expenseTotal) * 100).toFixed(2)}%` : "0.00%",
      amount: formatCurrency(categoryTotals[name].amount),
      count: `${categoryTotals[name].count}笔`,
      color: BREAKDOWN_COLORS[index % BREAKDOWN_COLORS.length]
    }));
  const rows = [
    { label: "总计", expense: formatCurrency(expenseTotal), income: formatCurrency(incomeTotal + refundTotal), balance: formatBalance(balance) },
    { label: "日均", expense: formatCurrency(expenseTotal / dayCount), income: formatCurrency((incomeTotal + refundTotal) / dayCount), balance: formatBalance(balance / dayCount) },
    ...Object.keys(dailyTotals).sort((left, right) => Number(right) - Number(left)).map((day) => ({
      label: `${monthNumber}-${day}`,
      expense: formatCurrency(dailyTotals[day].expense),
      income: formatCurrency(dailyTotals[day].income),
      balance: formatBalance(dailyTotals[day].income - dailyTotals[day].expense)
    }))
  ];

  return {
    title: "统计",
    monthLabel: formatMonthLabel(month),
    timeRanges: ["周", "月", "年", "全部", "范围"],
    activeRange: "月",
    summarySections: [
      { title: "收支统计", metrics: [
        { label: "支出", value: formatCurrency(expenseTotal) },
        { label: "收入", value: formatCurrency(incomeTotal) },
        { label: "结余", value: formatBalance(balance) },
        { label: "日均支出", value: formatCurrency(expenseTotal / dayCount) }
      ] },
      { title: "报销统计", metrics: [
        { label: "待报销", value: formatCurrency(0) },
        { label: "报销入账", value: formatCurrency(refundTotal) }
      ] },
      { title: "流转统计", metrics: [
        { label: "还款", value: formatCurrency(0) },
        { label: "收款", value: formatCurrency(transferTotal) }
      ] }
    ],
    trendSeries: Object.keys(dailyTotals).sort((left, right) => Number(left) - Number(right)).map((day) => {
      const value = dailyTotals[day].income - dailyTotals[day].expense;
      return {
        label: `${monthNumber}-${day}`,
        value,
        barHeight: Math.abs(value) > 0 ? 80 : 12
      };
    }),
    categoryBreakdown: breakdown,
    monthlyTable: rows
  };
}

function buildAssetsData() {
  return {
    title: "资产",
    description: "资产视图即将上线，后续会接入账户、负债与净资产追踪。",
    placeholders: [
      { title: "账户总览", description: "按账户查看余额、可用额度与资金流向。" },
      { title: "负债追踪", description: "查看信用卡、借款与还款提醒。" },
      { title: "净资产趋势", description: "用时间轴追踪净资产与现金流变化。" }
    ]
  };
}

module.exports = {
  buildAssetsData,
  buildManualEntryCategories,
  buildMobileCalendarData,
  buildMobileLedgerData,
  buildMobileStatsData,
  formatCurrency,
  getIconForLabel
};

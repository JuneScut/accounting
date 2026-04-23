import type {
  CalendarDay,
  ManualEntryCategory,
  ManualEntryCategoryMap,
  MobileAssetsData,
  MobileCalendarData,
  MobileLedgerData,
  MobileStatsData,
} from "./types";
import {
  DEFAULT_MOBILE_MONTH,
  formatMonthLabel,
  isDefaultMobileMonth,
} from "./month";

export const mobileLedgerData: MobileLedgerData = {
  title: "日常账本",
  monthLabel: "2026年3月",
  summary: {
    eyebrow: "本月结余",
    amount: "¥6,580.45",
    supporting: [
      { label: "总预算", value: "¥7,500.00" },
      { label: "剩余日均", value: "¥0.00" },
    ],
    metrics: [
      { label: "本月支出", value: "¥919.55", tone: "expense" },
      { label: "本月收入", value: "¥0.00", tone: "income" },
      { label: "退款", value: "¥0.00", tone: "refund" },
    ],
  },
  groupedEntries: [
    {
      dateLabel: "03/16",
      weekdayLabel: "星期一",
      totalExpense: "¥165.44",
      entries: [
        {
          id: "2026-03-16-shirt",
          category: "服饰",
          time: "09:48",
          amount: "-¥165.44",
          tone: "expense",
          icon: "shirt",
        },
      ],
    },
    {
      dateLabel: "03/12",
      weekdayLabel: "星期四",
      totalExpense: "¥214.76",
      entries: [
        {
          id: "2026-03-12-gift",
          category: "人情",
          time: "10:46",
          amount: "-¥199.26",
          tone: "expense",
          icon: "gift",
        },
        {
          id: "2026-03-12-bottle",
          category: "日用",
          time: "10:40",
          amount: "-¥15.50",
          tone: "expense",
          icon: "bottle",
        },
      ],
    },
    {
      dateLabel: "03/11",
      weekdayLabel: "星期三",
      totalExpense: "¥62.80",
      entries: [
        {
          id: "2026-03-11-phone",
          category: "通讯",
          time: "10:47",
          amount: "-¥50.00",
          tone: "expense",
          icon: "phone",
        },
        {
          id: "2026-03-11-fruit",
          category: "餐饮-水果",
          time: "10:41",
          amount: "-¥12.80",
          tone: "expense",
          icon: "fruit",
        },
      ],
    },
  ],
};

export const mobileCalendarData: MobileCalendarData = {
  title: "日常账本",
  monthLabel: "2026年03月",
  weekdays: ["周日", "周一", "周二", "周三", "周四", "周五", "周六"],
  days: [
    { id: "1", day: 1, expense: "-44.3", income: "+0", lunarLabel: "", isCurrentMonth: true },
    { id: "2", day: 2, expense: "-100", income: "+0", lunarLabel: "", isCurrentMonth: true },
    { id: "3", day: 3, expense: "", income: "", lunarLabel: "十五", isCurrentMonth: true },
    { id: "4", day: 4, expense: "-46.99", income: "+0", lunarLabel: "", isCurrentMonth: true },
    { id: "5", day: 5, expense: "", income: "", lunarLabel: "十七", isCurrentMonth: true },
    { id: "6", day: 6, expense: "", income: "", lunarLabel: "十八", isCurrentMonth: true },
    { id: "7", day: 7, expense: "-281.26", income: "+0", lunarLabel: "", isCurrentMonth: true },
    { id: "8", day: 8, expense: "-4", income: "+0", lunarLabel: "", isCurrentMonth: true },
    { id: "9", day: 9, expense: "", income: "", lunarLabel: "廿一", isCurrentMonth: true },
    { id: "10", day: 10, expense: "", income: "", lunarLabel: "廿二", isCurrentMonth: true },
    { id: "11", day: 11, expense: "-62.8", income: "+0", lunarLabel: "", isCurrentMonth: true },
    { id: "12", day: 12, expense: "-214.76", income: "+0", lunarLabel: "", isCurrentMonth: true },
    { id: "13", day: 13, expense: "", income: "", lunarLabel: "廿五", isCurrentMonth: true },
    { id: "14", day: 14, expense: "", income: "", lunarLabel: "廿六", isCurrentMonth: true },
    { id: "15", day: 15, expense: "", income: "", lunarLabel: "廿七", isCurrentMonth: true },
    { id: "16", day: 16, expense: "-165.44", income: "+0", lunarLabel: "", isCurrentMonth: true },
    { id: "17", day: 17, expense: "", income: "", lunarLabel: "廿九", isCurrentMonth: true },
    { id: "18", day: 18, expense: "", income: "", lunarLabel: "三十", isCurrentMonth: true },
    { id: "19", day: 19, expense: "", income: "", lunarLabel: "二月", isCurrentMonth: true },
    { id: "20", day: 20, expense: "", income: "", lunarLabel: "初二", isCurrentMonth: true },
    { id: "21", day: 21, expense: "", income: "", lunarLabel: "初三", isCurrentMonth: true },
    { id: "22", day: 22, expense: "", income: "", lunarLabel: "初四", isCurrentMonth: true },
    { id: "23", day: 23, expense: "", income: "", lunarLabel: "初五", isCurrentMonth: true },
    { id: "24", day: 24, expense: "", income: "", lunarLabel: "初六", isCurrentMonth: true },
    { id: "25", day: 25, expense: "", income: "", lunarLabel: "初七", isCurrentMonth: true },
    { id: "26", day: 26, expense: "", income: "", lunarLabel: "初八", isCurrentMonth: true },
    { id: "27", day: 27, expense: "", income: "", lunarLabel: "初九", isCurrentMonth: true },
    { id: "28", day: 28, expense: "", income: "", lunarLabel: "初十", isCurrentMonth: true },
    { id: "29", day: 29, expense: "", income: "", lunarLabel: "十一", isCurrentMonth: true },
    { id: "30", day: 30, expense: "", income: "", lunarLabel: "十二", isCurrentMonth: true },
    { id: "31", day: 31, expense: "", income: "", lunarLabel: "十三", isCurrentMonth: true },
    { id: "32", day: 1, expense: "", income: "", lunarLabel: "愚人节", isCurrentMonth: false },
    { id: "33", day: 2, expense: "", income: "", lunarLabel: "十五", isCurrentMonth: false },
    { id: "34", day: 3, expense: "", income: "", lunarLabel: "十六", isCurrentMonth: false },
    { id: "35", day: 4, expense: "", income: "", lunarLabel: "十七", isCurrentMonth: false },
    { id: "36", day: 5, expense: "", income: "", lunarLabel: "清明节", isCurrentMonth: false },
    { id: "37", day: 6, expense: "", income: "", lunarLabel: "十九", isCurrentMonth: false },
    { id: "38", day: 7, expense: "", income: "", lunarLabel: "二十", isCurrentMonth: false },
    { id: "39", day: 8, expense: "", income: "", lunarLabel: "廿一", isCurrentMonth: false },
    { id: "40", day: 9, expense: "", income: "", lunarLabel: "廿二", isCurrentMonth: false },
    { id: "41", day: 10, expense: "", income: "", lunarLabel: "廿三", isCurrentMonth: false },
    { id: "42", day: 11, expense: "", income: "", lunarLabel: "廿四", isCurrentMonth: false },
  ],
  emptyStateLabel: "暂无数据",
};

export const mobileStatsData: MobileStatsData = {
  title: "统计",
  monthLabel: "2026年3月",
  timeRanges: ["周", "月", "年", "全部", "范围"],
  activeRange: "月",
  summarySections: [
    {
      title: "收支统计",
      icon: "coins",
      metrics: [
        { label: "支出", value: "¥919.55" },
        { label: "收入", value: "¥0.00" },
        { label: "结余", value: "-¥919.55" },
        { label: "日均支出", value: "¥114.94" },
      ],
    },
    {
      title: "报销统计",
      icon: "ledger",
      metrics: [
        { label: "待报销", value: "¥0.00" },
        { label: "报销入账", value: "¥0.00" },
      ],
    },
    {
      title: "流转统计",
      icon: "swap",
      metrics: [
        { label: "还款", value: "¥0.00" },
        { label: "收款", value: "¥0.00" },
      ],
    },
  ],
  trendSeries: [
    { label: "3-1", value: 0 },
    { label: "3-8", value: 0 },
    { label: "3-12", value: 0 },
    { label: "3-16", value: 0 },
    { label: "3-31", value: 0 },
  ],
  categoryBreakdown: [
    { name: "人情", percent: "43.34%", amount: "¥398.29", count: "2笔", color: "#e38e82" },
    { name: "餐饮", percent: "19.89%", amount: "¥182.89", count: "3笔", color: "#efb168" },
    { name: "服饰", percent: "17.99%", amount: "¥165.44", count: "1笔", color: "#f0cb68" },
    { name: "交通", percent: "10.87%", amount: "¥100.00", count: "2笔", color: "#78b9dd" },
    { name: "通讯", percent: "5.44%", amount: "¥50.00", count: "1笔", color: "#8aa0f8" },
  ],
  monthlyTable: [
    { label: "总计", expense: "¥919.55", income: "¥0.00", balance: "-¥919.55" },
    { label: "日均", expense: "¥114.94", income: "¥0.00", balance: "-¥114.94" },
    { label: "3-16", expense: "¥165.44", income: "¥0.00", balance: "-¥165.44" },
    { label: "3-12", expense: "¥214.76", income: "¥0.00", balance: "-¥214.76" },
    { label: "3-11", expense: "¥62.80", income: "¥0.00", balance: "-¥62.80" },
    { label: "3-8", expense: "¥4.00", income: "¥0.00", balance: "-¥4.00" },
    { label: "3-7", expense: "¥281.26", income: "¥0.00", balance: "-¥281.26" },
    { label: "3-4", expense: "¥46.99", income: "¥0.00", balance: "-¥46.99" },
    { label: "3-2", expense: "¥100.00", income: "¥0.00", balance: "-¥100.00" },
    { label: "3-1", expense: "¥44.30", income: "¥0.00", balance: "-¥44.30" },
  ],
};

export const mobileAssetsData: MobileAssetsData = {
  title: "资产",
  description: "资产视图即将上线，后续会接入账户、负债与净资产追踪。",
  placeholders: [
    { title: "账户总览", description: "按账户查看余额、可用额度与资金流向。" },
    { title: "负债追踪", description: "查看信用卡、借款与还款提醒。" },
    { title: "净资产趋势", description: "用时间轴追踪净资产与现金流变化。" },
  ],
};

const expenseManualEntryCategories: ManualEntryCategory[] = [
  {
    id: "food",
    label: "餐饮",
    icon: "fruit",
    subcategories: [
      { id: "food-general", label: "餐饮", icon: "fruit" },
      { id: "food-meals", label: "餐饮-三餐", icon: "bottle" },
      { id: "food-snacks", label: "餐饮-零食", icon: "gift" },
      { id: "food-fruit", label: "餐饮-水果", icon: "fruit" },
      { id: "food-grocery", label: "餐饮-买菜", icon: "bag" },
      { id: "food-tea", label: "餐饮-奶茶", icon: "bottle" },
      { id: "food-coffee", label: "餐饮-咖啡", icon: "bottle" },
    ],
  },
  {
    id: "shopping",
    label: "购物",
    icon: "bag",
    subcategories: [
      { id: "shopping-daily", label: "购物-日常", icon: "bag" },
      { id: "shopping-home", label: "购物-家居", icon: "bag" },
      { id: "shopping-online", label: "购物-网购", icon: "phone" },
    ],
  },
  {
    id: "clothing",
    label: "服饰",
    icon: "shirt",
    subcategories: [
      { id: "clothing-tops", label: "服饰-上衣", icon: "shirt" },
      { id: "clothing-shoes", label: "服饰-鞋靴", icon: "shirt" },
      { id: "clothing-accessories", label: "服饰-配件", icon: "gift" },
    ],
  },
  {
    id: "daily",
    label: "日用",
    icon: "bottle",
    subcategories: [
      { id: "daily-clean", label: "日用-清洁", icon: "bottle" },
      { id: "daily-paper", label: "日用-纸品", icon: "bag" },
      { id: "daily-storage", label: "日用-收纳", icon: "bag" },
    ],
  },
  {
    id: "digital",
    label: "数码",
    icon: "phone",
    subcategories: [
      { id: "digital-app", label: "数码-配件", icon: "phone" },
      { id: "digital-device", label: "数码-设备", icon: "phone" },
    ],
  },
  {
    id: "beauty",
    label: "美妆",
    icon: "bottle",
    subcategories: [
      { id: "beauty-skincare", label: "美妆-护肤", icon: "bottle" },
      { id: "beauty-cosmetic", label: "美妆-彩妆", icon: "gift" },
    ],
  },
  {
    id: "transport",
    label: "交通",
    icon: "phone",
    subcategories: [
      { id: "transport-metro", label: "交通-地铁", icon: "phone" },
      { id: "transport-taxi", label: "交通-打车", icon: "phone" },
      { id: "transport-fuel", label: "交通-油费", icon: "phone" },
    ],
  },
  {
    id: "social",
    label: "人情",
    icon: "gift",
    subcategories: [
      { id: "social-gift", label: "人情-礼物", icon: "gift" },
      { id: "social-dinner", label: "人情-请客", icon: "gift" },
      { id: "social-red-pocket", label: "人情-红包", icon: "gift" },
    ],
  },
  {
    id: "medical",
    label: "医疗",
    icon: "phone",
    subcategories: [
      { id: "medical-clinic", label: "医疗-门诊", icon: "phone" },
      { id: "medical-drug", label: "医疗-药品", icon: "bottle" },
    ],
  },
  {
    id: "sport",
    label: "运动",
    icon: "shirt",
    subcategories: [
      { id: "sport-gym", label: "运动-健身", icon: "shirt" },
      { id: "sport-equipment", label: "运动-装备", icon: "shirt" },
    ],
  },
  {
    id: "study",
    label: "学习",
    icon: "gift",
    subcategories: [
      { id: "study-book", label: "学习-书籍", icon: "gift" },
      { id: "study-course", label: "学习-课程", icon: "gift" },
    ],
  },
  {
    id: "office",
    label: "办公",
    icon: "bag",
    subcategories: [
      { id: "office-supplies", label: "办公-文具", icon: "bag" },
      { id: "office-service", label: "办公-服务", icon: "phone" },
    ],
  },
];

const incomeManualEntryCategories: ManualEntryCategory[] = [
  {
    id: "salary",
    label: "工资",
    icon: "bag",
    subcategories: [
      { id: "salary-base", label: "工资-基本工资", icon: "bag" },
      { id: "salary-performance", label: "工资-绩效", icon: "gift" },
      { id: "salary-allowance", label: "工资-补贴", icon: "bottle" },
    ],
  },
  {
    id: "bonus",
    label: "奖金",
    icon: "gift",
    subcategories: [
      { id: "bonus-year-end", label: "奖金-年终奖", icon: "gift" },
      { id: "bonus-project", label: "奖金-项目奖", icon: "gift" },
      { id: "bonus-commission", label: "奖金-提成", icon: "gift" },
    ],
  },
  {
    id: "red-pocket",
    label: "红包",
    icon: "gift",
    subcategories: [
      { id: "red-pocket-wechat", label: "红包-微信红包", icon: "gift" },
      { id: "red-pocket-alipay", label: "红包-支付宝红包", icon: "gift" },
      { id: "red-pocket-gift", label: "红包-礼金", icon: "gift" },
    ],
  },
  {
    id: "reimbursement",
    label: "报销入账",
    icon: "bottle",
    subcategories: [
      { id: "reimbursement-travel", label: "报销入账-差旅报销", icon: "phone" },
      { id: "reimbursement-office", label: "报销入账-办公报销", icon: "bag" },
      { id: "reimbursement-meal", label: "报销入账-餐饮报销", icon: "fruit" },
    ],
  },
  {
    id: "transfer-income",
    label: "转账收入",
    icon: "phone",
    subcategories: [
      { id: "transfer-income-personal", label: "转账收入-他人转入", icon: "phone" },
      { id: "transfer-income-collect", label: "转账收入-收款到账", icon: "phone" },
    ],
  },
  {
    id: "investment",
    label: "理财收益",
    icon: "bottle",
    subcategories: [
      { id: "investment-interest", label: "理财收益-利息", icon: "bottle" },
      { id: "investment-fund", label: "理财收益-基金收益", icon: "gift" },
      { id: "investment-dividend", label: "理财收益-分红", icon: "gift" },
    ],
  },
  {
    id: "side-job",
    label: "副业",
    icon: "shirt",
    subcategories: [
      { id: "side-job-freelance", label: "副业-接单", icon: "shirt" },
      { id: "side-job-part-time", label: "副业-兼职", icon: "shirt" },
    ],
  },
  {
    id: "other-income",
    label: "其他收入",
    icon: "dots",
    subcategories: [
      { id: "other-income-reward", label: "其他收入-奖励", icon: "gift" },
      { id: "other-income-refund", label: "其他收入-退款返还", icon: "bottle" },
      { id: "other-income-extra", label: "其他收入-意外收入", icon: "dots" },
    ],
  },
];

const transferManualEntryCategories: ManualEntryCategory[] = [
  {
    id: "account-transfer",
    label: "账户互转",
    icon: "phone",
    subcategories: [
      { id: "account-transfer-bank", label: "账户互转-银行卡", icon: "phone" },
      { id: "account-transfer-wallet", label: "账户互转-钱包", icon: "bag" },
      { id: "account-transfer-platform", label: "账户互转-平台账户", icon: "bottle" },
    ],
  },
  {
    id: "repayment",
    label: "还款",
    icon: "gift",
    subcategories: [
      { id: "repayment-credit-card", label: "还款-信用卡", icon: "gift" },
      { id: "repayment-huabei", label: "还款-花呗", icon: "gift" },
      { id: "repayment-loan", label: "还款-借款", icon: "gift" },
    ],
  },
  {
    id: "collection",
    label: "收款",
    icon: "bag",
    subcategories: [
      { id: "collection-personal", label: "收款-个人往来", icon: "bag" },
      { id: "collection-business", label: "收款-业务回款", icon: "bag" },
    ],
  },
  {
    id: "advance",
    label: "备用金",
    icon: "bottle",
    subcategories: [
      { id: "advance-company", label: "备用金-公司垫付", icon: "bottle" },
      { id: "advance-personal", label: "备用金-个人垫付", icon: "bottle" },
    ],
  },
];

export const manualEntryCategoriesByMode: ManualEntryCategoryMap = {
  expense: expenseManualEntryCategories,
  income: incomeManualEntryCategories,
  transfer: transferManualEntryCategories,
};

function buildEmptyCalendarDays(month: string): CalendarDay[] {
  const [year, monthValue] = month.split("-").map(Number);
  const firstDay = new Date(Date.UTC(year, monthValue - 1, 1));
  const firstWeekday = firstDay.getUTCDay();
  const daysInMonth = new Date(Date.UTC(year, monthValue, 0)).getUTCDate();
  const daysInPreviousMonth = new Date(
    Date.UTC(year, monthValue - 1, 0),
  ).getUTCDate();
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

export function getMobileLedgerData(month: string): MobileLedgerData {
  if (isDefaultMobileMonth(month)) {
    return mobileLedgerData;
  }

  return {
    ...mobileLedgerData,
    monthLabel: formatMonthLabel(month),
    summary: {
      ...mobileLedgerData.summary,
      amount: "¥0.00",
      supporting: [
        { label: "总预算", value: "¥0.00" },
        { label: "剩余日均", value: "¥0.00" },
      ],
      metrics: [
        { label: "本月支出", value: "¥0.00", tone: "expense" },
        { label: "本月收入", value: "¥0.00", tone: "income" },
        { label: "退款", value: "¥0.00", tone: "refund" },
      ],
    },
    groupedEntries: [],
  };
}

export function getMobileCalendarData(month: string): MobileCalendarData {
  if (isDefaultMobileMonth(month)) {
    return mobileCalendarData;
  }

  return {
    ...mobileCalendarData,
    monthLabel: formatMonthLabel(month, { paddedMonth: true }),
    days: buildEmptyCalendarDays(month),
  };
}

export { DEFAULT_MOBILE_MONTH };

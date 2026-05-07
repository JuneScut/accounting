const api = require("../../services/api");
const { normalizeMonthParam, shiftMonth, getCurrentMonthParam } = require("../../utils/month");
const { buildMobileStatsData } = require("../../utils/mobile-data");

Page({
  data: {
    month: getCurrentMonthParam(),
    previousMonth: "",
    nextMonth: "",
    loading: true,
    error: "",
    statsData: null,
    rangeLabels: ["月"],
    activeRange: "月"
  },

  onLoad(options) {
    this.setMonth(normalizeMonthParam(options && options.month));
  },

  onShow() {
    this.loadData();
  },

  onPullDownRefresh() {
    this.loadData().finally(() => wx.stopPullDownRefresh());
  },

  setMonth(month) {
    this.setData({
      month,
      previousMonth: shiftMonth(month, -1),
      nextMonth: shiftMonth(month, 1)
    });
  },

  switchMonth(event) {
    this.setMonth(event.currentTarget.dataset.month);
    this.loadData();
  },

  async loadData() {
    this.setData({ loading: true, error: "" });
    try {
      const [categories, transactions] = await Promise.all([
        api.getCategories(),
        api.getTransactions()
      ]);
      const statsData = buildMobileStatsData(this.data.month, categories, transactions);
      this.setData({
        statsData,
        loading: false,
        rangeLabels: statsData.timeRanges,
        activeRange: statsData.activeRange
      });
    } catch (error) {
      this.setData({ loading: false, error: error.message || "加载失败" });
    }
  }
});

const api = require("../../services/api");
const { normalizeMonthParam, shiftMonth } = require("../../utils/month");
const { buildMobileCalendarData } = require("../../utils/mobile-data");

Page({
  data: {
    month: "",
    previousMonth: "",
    nextMonth: "",
    loading: true,
    error: "",
    calendarData: null
  },

  onLoad(options) {
    this.setMonth(normalizeMonthParam(options && options.month));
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

  goBack() {
    wx.navigateBack();
  },

  async loadData() {
    this.setData({ loading: true, error: "" });
    try {
      const transactions = await api.getTransactions();
      this.setData({
        calendarData: buildMobileCalendarData(this.data.month, transactions),
        loading: false
      });
    } catch (error) {
      this.setData({ loading: false, error: error.message || "加载失败" });
    }
  }
});

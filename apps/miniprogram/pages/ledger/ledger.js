const api = require("../../services/api");
const { normalizeMonthParam, shiftMonth, getCurrentMonthParam } = require("../../utils/month");
const { buildMobileLedgerData } = require("../../utils/mobile-data");

Page({
  data: {
    month: getCurrentMonthParam(),
    previousMonth: "",
    nextMonth: "",
    loading: true,
    error: "",
    ledgerData: null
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
    const month = event.currentTarget.dataset.month;
    this.setMonth(month);
    this.loadData();
  },

  resetMonth() {
    this.setMonth(getCurrentMonthParam());
    this.loadData();
  },

  async loadData() {
    this.setData({ loading: true, error: "" });
    try {
      const [categories, transactions] = await Promise.all([
        api.getCategories(),
        api.getTransactions()
      ]);
      this.setData({
        ledgerData: buildMobileLedgerData(this.data.month, categories, transactions),
        loading: false
      });
    } catch (error) {
      this.setData({
        loading: false,
        error: error.message || "加载失败"
      });
    }
  },

  goEntry() {
    wx.navigateTo({
      url: `/pages/entry/entry?month=${this.data.month}`
    });
  },

  goCalendar() {
    wx.navigateTo({
      url: `/pages/calendar/calendar?month=${this.data.month}`
    });
  },

  deleteEntry(event) {
    const transactionId = event.currentTarget.dataset.transactionId;
    if (!transactionId) {
      return;
    }

    wx.showModal({
      title: "删除账目",
      content: "确认删除这笔流水？",
      confirmText: "删除",
      success: async (result) => {
        if (!result.confirm) {
          return;
        }

        try {
          await api.deleteTransaction(transactionId);
          wx.showToast({ title: "已删除", icon: "success" });
          this.loadData();
        } catch (error) {
          wx.showToast({ title: "删除失败", icon: "error" });
        }
      }
    });
  }
});

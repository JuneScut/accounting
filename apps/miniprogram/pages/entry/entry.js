const api = require("../../services/api");
const { normalizeMonthParam, getDefaultDateForMonth } = require("../../utils/month");
const { buildManualEntryCategories } = require("../../utils/mobile-data");

const MODES = [
  { id: "expense", label: "支出" },
  { id: "income", label: "收入" },
  { id: "transfer", label: "转账" }
];

function getCurrentTimeLabel() {
  const now = new Date();
  return `${String(now.getHours()).padStart(2, "0")}:${String(now.getMinutes()).padStart(2, "0")}`;
}

Page({
  data: {
    month: "",
    modes: MODES,
    mode: "expense",
    modeIndex: 0,
    amount: "",
    note: "",
    selectedDate: "",
    selectedTime: "",
    loading: true,
    saving: false,
    categoriesByMode: {},
    categories: [],
    subcategories: [],
    categoryIndex: 0,
    subcategoryIndex: 0,
    canSubmit: false
  },

  onLoad(options) {
    const month = normalizeMonthParam(options && options.month);
    this.setData({
      month,
      selectedDate: getDefaultDateForMonth(month),
      selectedTime: getCurrentTimeLabel()
    });
    this.loadCategories();
  },

  async loadCategories() {
    this.setData({ loading: true });
    try {
      const categories = await api.getCategories();
      const categoriesByMode = buildManualEntryCategories(categories);
      this.setData({ categoriesByMode, loading: false });
      this.applyMode("expense");
    } catch (error) {
      this.setData({ loading: false });
      wx.showToast({ title: "分类加载失败", icon: "error" });
    }
  },

  applyMode(mode) {
    const categories = this.data.categoriesByMode[mode] || [];
    const subcategories = categories[0] ? categories[0].subcategories : [];
    this.setData({
      mode,
      modeIndex: MODES.findIndex((item) => item.id === mode),
      categories,
      subcategories,
      categoryIndex: 0,
      subcategoryIndex: 0
    });
    this.updateSubmitState();
  },

  onModeTap(event) {
    this.applyMode(event.currentTarget.dataset.mode);
  },

  onCategoryChange(event) {
    const categoryIndex = Number(event.detail.value);
    const category = this.data.categories[categoryIndex];
    this.setData({
      categoryIndex,
      subcategoryIndex: 0,
      subcategories: category ? category.subcategories : []
    });
    this.updateSubmitState();
  },

  onSubcategoryChange(event) {
    this.setData({ subcategoryIndex: Number(event.detail.value) });
    this.updateSubmitState();
  },

  onDateChange(event) {
    this.setData({ selectedDate: event.detail.value });
  },

  onTimeChange(event) {
    this.setData({ selectedTime: event.detail.value });
  },

  onAmountInput(event) {
    this.setData({ amount: event.detail.value });
    this.updateSubmitState();
  },

  onNoteInput(event) {
    this.setData({ note: event.detail.value });
  },

  updateSubmitState() {
    const category = this.data.categories[this.data.categoryIndex];
    const subcategory = this.data.subcategories[this.data.subcategoryIndex];
    const amount = Number(this.data.amount);
    this.setData({
      canSubmit: Boolean(amount > 0 && category && category.apiId && subcategory && subcategory.apiId)
    });
  },

  async submit() {
    if (!this.data.canSubmit || this.data.saving) {
      return;
    }

    const category = this.data.categories[this.data.categoryIndex];
    const subcategory = this.data.subcategories[this.data.subcategoryIndex];
    const payload = {
      amount: Number(Number(this.data.amount).toFixed(2)),
      type: this.data.mode,
      categoryId: category.apiId,
      subcategoryId: subcategory.apiId,
      occurredAt: `${this.data.selectedDate}T${this.data.selectedTime}:00Z`,
      note: this.data.note,
      merchant: "",
      source: "manual"
    };

    this.setData({ saving: true });
    try {
      await api.createTransaction(payload);
      wx.showToast({ title: "已保存", icon: "success" });
      setTimeout(() => wx.navigateBack(), 350);
    } catch (error) {
      wx.showToast({ title: "保存失败", icon: "error" });
      this.setData({ saving: false });
    }
  }
});

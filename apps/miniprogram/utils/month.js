const DEFAULT_MOBILE_MONTH = "2026-03";
const MONTH_PARAM_PATTERN = /^\d{4}-(0[1-9]|1[0-2])$/;

function getCurrentMonthParam(date = new Date()) {
  const year = date.getFullYear();
  const month = String(date.getMonth() + 1).padStart(2, "0");
  return `${year}-${month}`;
}

function normalizeMonthParam(raw) {
  if (raw && MONTH_PARAM_PATTERN.test(raw)) {
    return raw;
  }
  return DEFAULT_MOBILE_MONTH;
}

function shiftMonth(month, offset) {
  const [year, monthValue] = month.split("-").map(Number);
  const cursor = new Date(Date.UTC(year, monthValue - 1 + offset, 1));
  return `${cursor.getUTCFullYear()}-${String(cursor.getUTCMonth() + 1).padStart(2, "0")}`;
}

function formatMonthLabel(month, options = {}) {
  const [year, monthValue] = month.split("-").map(Number);
  const renderedMonth = options.paddedMonth ? String(monthValue).padStart(2, "0") : String(monthValue);
  return `${year}年${renderedMonth}月`;
}

function getDefaultDateForMonth(month, referenceDate = new Date()) {
  const [year, monthValue] = month.split("-").map(Number);
  const lastDay = new Date(year, monthValue, 0).getDate();
  const day = Math.min(referenceDate.getDate(), lastDay);
  return `${month}-${String(day).padStart(2, "0")}`;
}

module.exports = {
  DEFAULT_MOBILE_MONTH,
  getCurrentMonthParam,
  normalizeMonthParam,
  shiftMonth,
  formatMonthLabel,
  getDefaultDateForMonth
};

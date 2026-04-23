const MONTH_PARAM_PATTERN = /^\d{4}-(0[1-9]|1[0-2])$/;

export const DEFAULT_MOBILE_MONTH = "2026-03";

export function getCurrentMonthParam(date = new Date()) {
  const year = date.getFullYear();
  const month = `${date.getMonth() + 1}`.padStart(2, "0");

  return `${year}-${month}`;
}

export function normalizeMonthParam(raw?: string | string[]) {
  const value = Array.isArray(raw) ? raw[0] : raw;

  if (value && MONTH_PARAM_PATTERN.test(value)) {
    return value;
  }

  return DEFAULT_MOBILE_MONTH;
}

export function shiftMonth(month: string, offset: number) {
  const [year, monthValue] = month.split("-").map(Number);
  const cursor = new Date(Date.UTC(year, monthValue - 1 + offset, 1));
  const nextYear = cursor.getUTCFullYear();
  const nextMonth = `${cursor.getUTCMonth() + 1}`.padStart(2, "0");

  return `${nextYear}-${nextMonth}`;
}

export function buildMonthHref(pathname: string, month: string) {
  return `${pathname}?month=${month}`;
}

export function formatMonthLabel(
  month: string,
  options?: { paddedMonth?: boolean },
) {
  const [year, monthValue] = month.split("-").map(Number);
  const renderedMonth = options?.paddedMonth
    ? `${monthValue}`.padStart(2, "0")
    : `${monthValue}`;

  return `${year}年${renderedMonth}月`;
}

export function isDefaultMobileMonth(month: string) {
  return month === DEFAULT_MOBILE_MONTH;
}

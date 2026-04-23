import React from "react";

import type { CalendarDay } from "../../lib/types";

export function CalendarDayCell({ day }: { day: CalendarDay }) {
  return (
    <article className={`calendar-day${day.isCurrentMonth ? "" : " is-muted"}`}>
      <div className="calendar-day__date">{day.day}</div>
      {day.expense ? <div className="calendar-day__expense">{day.expense}</div> : null}
      {day.income ? <div className="calendar-day__income">{day.income}</div> : null}
      <div className="calendar-day__lunar">{day.lunarLabel || "\u3000"}</div>
    </article>
  );
}

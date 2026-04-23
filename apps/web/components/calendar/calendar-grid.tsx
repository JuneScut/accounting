import React from "react";

import type { MobileCalendarData } from "../../lib/types";
import { CalendarDayCell } from "./calendar-day-cell";

export function CalendarGrid({ data }: { data: MobileCalendarData }) {
  return (
    <section className="section-surface section-surface--calendar">
      <div className="calendar-grid">
        <div className="calendar-grid__header">
          {data.weekdays.map((weekday) => (
            <span key={weekday}>{weekday}</span>
          ))}
        </div>
        <div className="calendar-grid__body">
          {data.days.map((day) => (
            <CalendarDayCell key={day.id} day={day} />
          ))}
        </div>
      </div>
    </section>
  );
}

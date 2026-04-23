import React from "react";
import Link from "next/link";
import { ArrowLeftIcon, ArrowRightIcon, CalendarIcon } from "./icons";

export function MonthSwitcher({
  monthLabel,
  trailingActionLabel,
  previousHref,
  nextHref,
  trailingActionHref,
}: {
  monthLabel: string;
  trailingActionLabel?: string;
  previousHref?: string;
  nextHref?: string;
  trailingActionHref?: string;
}) {
  return (
    <section className="month-switcher">
      <div className="month-switcher__main">
        <h2 className="month-switcher__label">{monthLabel}</h2>
        <div className="month-switcher__arrows">
          {previousHref ? (
            <Link href={previousHref} className="mini-circle-button" aria-label="previous month">
              <ArrowLeftIcon />
            </Link>
          ) : (
            <button type="button" className="mini-circle-button" aria-label="previous month">
              <ArrowLeftIcon />
            </button>
          )}
          {nextHref ? (
            <Link href={nextHref} className="mini-circle-button" aria-label="next month">
              <ArrowRightIcon />
            </Link>
          ) : (
            <button type="button" className="mini-circle-button" aria-label="next month">
              <ArrowRightIcon />
            </button>
          )}
        </div>
      </div>
      {trailingActionLabel ? (
        trailingActionHref ? (
          <Link href={trailingActionHref} className="month-switcher__trailing">
            <CalendarIcon className="calendar-button-icon" />
            <span>{trailingActionLabel}</span>
          </Link>
        ) : (
          <button type="button" className="month-switcher__trailing">
            <CalendarIcon className="calendar-button-icon" />
            <span>{trailingActionLabel}</span>
          </button>
        )
      ) : null}
    </section>
  );
}

import React from "react";
import Link from "next/link";
import { ArrowLeftIcon, MoreIcon, PlusIcon, UserIcon } from "./icons";

type ActionIcon = "back" | "more" | "plus" | "user";

function renderActionIcon(icon: ActionIcon) {
  switch (icon) {
    case "back":
      return <ArrowLeftIcon />;
    case "plus":
      return <PlusIcon />;
    case "user":
      return <UserIcon />;
    case "more":
    default:
      return <MoreIcon />;
  }
}

export function TopActionBar({
  title,
  leadingIcon = "more",
  trailingIcon = "user",
  centerLabel,
  centerHref,
  leadingHref,
  trailingHref,
  leadingAriaLabel = "leading action",
  trailingAriaLabel = "trailing action",
}: {
  title: string;
  leadingIcon?: ActionIcon;
  trailingIcon?: ActionIcon;
  centerLabel?: string;
  centerHref?: string;
  leadingHref?: string;
  trailingHref?: string;
  leadingAriaLabel?: string;
  trailingAriaLabel?: string;
}) {
  return (
    <header className="top-action-bar">
      <div className="top-action-bar__row">
        {leadingHref ? (
          <Link href={leadingHref} className="circle-button" aria-label={leadingAriaLabel}>
            {renderActionIcon(leadingIcon)}
          </Link>
        ) : (
          <button type="button" className="circle-button" aria-label={leadingAriaLabel}>
            {renderActionIcon(leadingIcon)}
          </button>
        )}
        {centerLabel ? (
          centerHref ? (
            <Link href={centerHref} className="top-action-bar__badge">
              {centerLabel}
            </Link>
          ) : (
            <div className="top-action-bar__badge">{centerLabel}</div>
          )
        ) : (
          <div className="top-action-bar__spacer" />
        )}
        {trailingHref ? (
          <Link href={trailingHref} className="circle-button" aria-label={trailingAriaLabel}>
            {renderActionIcon(trailingIcon)}
          </Link>
        ) : (
          <button type="button" className="circle-button" aria-label={trailingAriaLabel}>
            {renderActionIcon(trailingIcon)}
          </button>
        )}
      </div>
      <h1 className="screen-title">{title}</h1>
    </header>
  );
}

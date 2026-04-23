import React from "react";
import type { LedgerIcon } from "../../lib/types";

type IconProps = {
  className?: string;
};

function iconClass(className?: string) {
  return className ?? "mobile-icon";
}

export function ArrowLeftIcon({ className }: IconProps) {
  return (
    <svg className={iconClass(className)} viewBox="0 0 24 24" fill="none" aria-hidden="true">
      <path d="M14.5 5 7.5 12l7 7" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" />
    </svg>
  );
}

export function ArrowRightIcon({ className }: IconProps) {
  return (
    <svg className={iconClass(className)} viewBox="0 0 24 24" fill="none" aria-hidden="true">
      <path d="m9.5 5 7 7-7 7" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" />
    </svg>
  );
}

export function PlusIcon({ className }: IconProps) {
  return (
    <svg className={iconClass(className)} viewBox="0 0 24 24" fill="none" aria-hidden="true">
      <path d="M12 5v14M5 12h14" stroke="currentColor" strokeWidth="2" strokeLinecap="round" />
    </svg>
  );
}

export function CloseIcon({ className }: IconProps) {
  return (
    <svg className={iconClass(className)} viewBox="0 0 24 24" fill="none" aria-hidden="true">
      <path d="M6 6 18 18M18 6 6 18" stroke="currentColor" strokeWidth="2" strokeLinecap="round" />
    </svg>
  );
}

export function MoreIcon({ className }: IconProps) {
  return (
    <svg className={iconClass(className)} viewBox="0 0 24 24" fill="currentColor" aria-hidden="true">
      <circle cx="6" cy="12" r="1.6" />
      <circle cx="12" cy="12" r="1.6" />
      <circle cx="18" cy="12" r="1.6" />
    </svg>
  );
}

export function UserIcon({ className }: IconProps) {
  return (
    <svg className={iconClass(className)} viewBox="0 0 24 24" fill="none" aria-hidden="true">
      <circle cx="12" cy="8" r="3.2" stroke="currentColor" strokeWidth="1.8" />
      <path d="M6.5 18.5c1.6-2.6 4-3.9 5.5-3.9s3.9 1.3 5.5 3.9" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" />
    </svg>
  );
}

export function CalendarIcon({ className }: IconProps) {
  return (
    <svg className={iconClass(className)} viewBox="0 0 24 24" fill="none" aria-hidden="true">
      <rect x="4.5" y="6" width="15" height="13.5" rx="3" stroke="currentColor" strokeWidth="1.8" />
      <path d="M8 4.5v3M16 4.5v3M4.5 10h15" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" />
    </svg>
  );
}

export function CoinsIcon({ className }: IconProps) {
  return (
    <svg className={iconClass(className)} viewBox="0 0 24 24" fill="none" aria-hidden="true">
      <ellipse cx="12" cy="7" rx="5.5" ry="2.7" stroke="currentColor" strokeWidth="1.8" />
      <path d="M6.5 7v4.8c0 1.5 2.5 2.7 5.5 2.7s5.5-1.2 5.5-2.7V7M6.5 11.8v4.4c0 1.5 2.5 2.8 5.5 2.8s5.5-1.3 5.5-2.8v-4.4" stroke="currentColor" strokeWidth="1.8" />
    </svg>
  );
}

export function LedgerTabIcon({ className }: IconProps) {
  return (
    <svg className={iconClass(className)} viewBox="0 0 24 24" fill="none" aria-hidden="true">
      <rect x="6" y="3.5" width="12" height="17" rx="2.5" stroke="currentColor" strokeWidth="1.8" />
      <path d="M9 8h6M9 12h6M9 16h4" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" />
    </svg>
  );
}

export function StackIcon({ className }: IconProps) {
  return (
    <svg className={iconClass(className)} viewBox="0 0 24 24" fill="none" aria-hidden="true">
      <path d="m12 4 8 4.4-8 4.4L4 8.4 12 4ZM4 12.2l8 4.4 8-4.4M4 16l8 4 8-4" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round" />
    </svg>
  );
}

export function StatsIcon({ className }: IconProps) {
  return (
    <svg className={iconClass(className)} viewBox="0 0 24 24" fill="none" aria-hidden="true">
      <rect x="4" y="11" width="4" height="9" rx="1.5" fill="currentColor" />
      <rect x="10" y="7" width="4" height="13" rx="1.5" fill="currentColor" />
      <rect x="16" y="4" width="4" height="16" rx="1.5" fill="currentColor" />
    </svg>
  );
}

export function TrendIcon({ className }: IconProps) {
  return (
    <svg className={iconClass(className)} viewBox="0 0 24 24" fill="none" aria-hidden="true">
      <path d="M5 17.5h14M6.5 15l4.1-4.1 2.7 2.7L17.5 9" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round" />
      <circle cx="10.6" cy="10.9" r="1" fill="currentColor" />
      <circle cx="13.3" cy="13.6" r="1" fill="currentColor" />
      <circle cx="17.5" cy="9" r="1" fill="currentColor" />
    </svg>
  );
}

export function PieIcon({ className }: IconProps) {
  return (
    <svg className={iconClass(className)} viewBox="0 0 24 24" fill="none" aria-hidden="true">
      <path d="M12 4.5v7.5h7.5" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round" />
      <path d="M19.2 13a7.2 7.2 0 1 1-8.2-8.2" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" />
    </svg>
  );
}

export function SwapIcon({ className }: IconProps) {
  return (
    <svg className={iconClass(className)} viewBox="0 0 24 24" fill="none" aria-hidden="true">
      <path d="M7 7h10m0 0-2.8-2.8M17 7l-2.8 2.8M17 17H7m0 0 2.8-2.8M7 17l2.8 2.8" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round" />
    </svg>
  );
}

export function BackspaceIcon({ className }: IconProps) {
  return (
    <svg className={iconClass(className)} viewBox="0 0 24 24" fill="none" aria-hidden="true">
      <path d="M10 7h8a2 2 0 0 1 2 2v6a2 2 0 0 1-2 2h-8l-5-5 5-5Z" stroke="currentColor" strokeWidth="1.8" strokeLinejoin="round" />
      <path d="m12 10 4 4M16 10l-4 4" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" />
    </svg>
  );
}

export function renderLedgerIcon(icon: LedgerIcon) {
  switch (icon) {
    case "shirt":
      return (
        <svg className="ledger-glyph" viewBox="0 0 24 24" fill="none" aria-hidden="true">
          <path d="m8 5 4 2.2L16 5l3 3.2-1.8 2.1-1.2-.7V19H8V9.6l-1.2.7L5 8.2 8 5Z" stroke="currentColor" strokeWidth="1.8" strokeLinejoin="round" />
        </svg>
      );
    case "gift":
      return (
        <svg className="ledger-glyph" viewBox="0 0 24 24" fill="none" aria-hidden="true">
          <path d="M12 8.5v10M6.5 10.2h11v8.3h-11zM7.5 8.5c0-1.4 1-2.5 2.3-2.5 1.8 0 2.2 2.1 2.2 2.1s.4-2.1 2.2-2.1c1.3 0 2.3 1.1 2.3 2.5H7.5Z" stroke="currentColor" strokeWidth="1.8" strokeLinejoin="round" />
        </svg>
      );
    case "bottle":
      return (
        <svg className="ledger-glyph" viewBox="0 0 24 24" fill="none" aria-hidden="true">
          <path d="M10 5h4M10.8 5v2.5L9 9.2V18a2 2 0 0 0 2 2h2a2 2 0 0 0 2-2V9.2l-1.8-1.7V5" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round" />
        </svg>
      );
    case "phone":
      return (
        <svg className="ledger-glyph" viewBox="0 0 24 24" fill="none" aria-hidden="true">
          <path d="M7.2 4.8c-.9.9-1.3 2.3-1 3.5 1.2 4.3 4.5 7.6 8.8 8.8 1.2.3 2.6-.1 3.5-1l1.1-1.1c.4-.4.4-1 0-1.4l-2.2-2.2c-.4-.4-1-.4-1.4 0l-.9.9a1 1 0 0 1-1 .2 8.1 8.1 0 0 1-3.9-3.9 1 1 0 0 1 .2-1l.9-.9c.4-.4.4-1 0-1.4L8.3 4.8c-.4-.4-1-.4-1.4 0L7.2 4.8Z" stroke="currentColor" strokeWidth="1.8" strokeLinejoin="round" />
        </svg>
      );
    case "fruit":
      return (
        <svg className="ledger-glyph" viewBox="0 0 24 24" fill="none" aria-hidden="true">
          <path d="M9 7.5c0-2.4 1.5-4.1 4.1-4.5-.8 1.3-.8 2.6-.1 4M6.2 10.2c0-2.1 1.8-3.7 3.9-3.7h3.8c2.1 0 3.9 1.6 3.9 3.7 0 4.8-3.2 9.3-5.8 9.3-2.6 0-5.8-4.5-5.8-9.3Z" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round" />
          <path d="M15.2 4.8c.8-.8 2.2-1 3.3-.5-.3 1.3-1.2 2.4-2.4 2.9" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" />
        </svg>
      );
    case "bag":
      return (
        <svg className="ledger-glyph" viewBox="0 0 24 24" fill="none" aria-hidden="true">
          <path d="M8 9V7a4 4 0 0 1 8 0v2M6.5 9h11l-.8 9.5a1.5 1.5 0 0 1-1.5 1.4H8.8a1.5 1.5 0 0 1-1.5-1.4L6.5 9Z" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round" />
        </svg>
      );
    case "dots":
      return <MoreIcon className="ledger-glyph" />;
    default:
      return <LedgerTabIcon className="ledger-glyph" />;
  }
}

export function renderNavIcon(icon: "ledger" | "stack" | "stats", className?: string) {
  switch (icon) {
    case "ledger":
      return <LedgerTabIcon className={className} />;
    case "stack":
      return <StackIcon className={className} />;
    case "stats":
      return <StatsIcon className={className} />;
    default:
      return null;
  }
}

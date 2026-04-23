import React from "react";
import Link from "next/link";
import { mobileTabs } from "../../lib/navigation";
import type { MobileTabId } from "../../lib/types";
import { renderNavIcon } from "./icons";

export function FloatingTabBar({ activeTab }: { activeTab: MobileTabId }) {
  return (
    <nav className="floating-tab-bar" aria-label="primary">
      {mobileTabs.map((item) => (
        <Link
          key={item.id}
          href={item.href}
          className={`floating-tab-bar__item${item.id === activeTab ? " is-active" : ""}`}
        >
          <span className="floating-tab-bar__icon">{renderNavIcon(item.icon)}</span>
          <span>{item.label}</span>
        </Link>
      ))}
    </nav>
  );
}

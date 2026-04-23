import React from "react";
import { FloatingTabBar } from "./floating-tab-bar";
import type { MobileTabId } from "../../lib/types";

export function MobileAppShell({
  activeTab,
  children,
}: {
  activeTab: MobileTabId;
  children: React.ReactNode;
}) {
  return (
    <main className="mobile-page">
      <div className="mobile-viewport">{children}</div>
      <FloatingTabBar activeTab={activeTab} />
    </main>
  );
}

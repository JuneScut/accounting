import React from "react";
import { AuthGate } from "../auth/auth-gate";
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
      <AuthGate>
        <div className="mobile-viewport">{children}</div>
        <FloatingTabBar activeTab={activeTab} />
      </AuthGate>
    </main>
  );
}

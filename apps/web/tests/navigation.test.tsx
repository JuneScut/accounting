import React from "react";
import { render, screen } from "@testing-library/react";

import { MobileAppShell } from "../components/mobile/app-shell";
import {
  mobileCalendarData,
  mobileLedgerData,
  mobileStatsData,
} from "../lib/mock-data";

describe("MobileAppShell", () => {
  it("renders the floating navigation labels", () => {
    render(
      <MobileAppShell activeTab="ledger">
        <div>body</div>
      </MobileAppShell>,
    );

    expect(screen.getByText("账本")).toBeInTheDocument();
    expect(screen.getByText("资产")).toBeInTheDocument();
    expect(screen.getByText("统计")).toBeInTheDocument();
  });
});

describe("mobile mock data", () => {
  it("exposes the three redesigned page datasets", () => {
    expect(mobileLedgerData.groupedEntries.length).toBeGreaterThan(0);
    expect(mobileCalendarData.days.length).toBeGreaterThan(0);
    expect(mobileStatsData.categoryBreakdown.length).toBeGreaterThan(0);
  });
});

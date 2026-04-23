import React from "react";
import { render, screen } from "@testing-library/react";

import CalendarPage from "../app/calendar/page";

describe("CalendarPage", () => {
  it("renders the monthly calendar with synced month navigation", async () => {
    render(await CalendarPage({ searchParams: Promise.resolve({ month: "2026-02" }) }));

    expect(screen.getByText("2026年02月")).toBeInTheDocument();
    expect(screen.getByText("周日")).toBeInTheDocument();
    expect(screen.getByRole("link", { name: "previous month" })).toHaveAttribute(
      "href",
      "/calendar?month=2026-01",
    );
    expect(screen.getByRole("link", { name: "next month" })).toHaveAttribute(
      "href",
      "/calendar?month=2026-03",
    );
    expect(screen.getByText("暂无数据")).toBeInTheDocument();
  });
});

import React from "react";
import { render, screen } from "@testing-library/react";

import StatsPage from "../app/stats/page";

describe("StatsPage", () => {
  it("renders the statistics overview panels", () => {
    render(<StatsPage />);

    expect(
      screen.getByRole("heading", { level: 1, name: "统计" }),
    ).toBeInTheDocument();
    expect(screen.getByText("收支统计")).toBeInTheDocument();
    expect(screen.getByText("支出分类详情")).toBeInTheDocument();
    expect(screen.getByText("月账单汇总 (CNY)")).toBeInTheDocument();
  });
});

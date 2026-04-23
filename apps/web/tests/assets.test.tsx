import React from "react";
import { render, screen } from "@testing-library/react";

import AssetsPage from "../app/assets/page";

describe("AssetsPage", () => {
  it("renders the placeholder asset experience", () => {
    render(<AssetsPage />);

    expect(
      screen.getByRole("heading", { level: 1, name: "资产" }),
    ).toBeInTheDocument();
    expect(screen.getByText("资产视图即将上线，后续会接入账户、负债与净资产追踪。")).toBeInTheDocument();
    expect(screen.getByText("账户总览")).toBeInTheDocument();
    expect(screen.getByText("净资产趋势")).toBeInTheDocument();
  });
});

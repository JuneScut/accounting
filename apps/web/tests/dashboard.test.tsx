import React from "react";
import { fireEvent, waitFor } from "@testing-library/react";
import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, vi } from "vitest";

import HomePage from "../app/page";
import { getCurrentMonthParam } from "../lib/month";

type ApiCategory = {
  id: number;
  name: string;
  type: string;
  parentId?: number;
  sortOrder: number;
  isActive: boolean;
};

type ApiTransaction = {
  id: number;
  amount: number;
  type: string;
  categoryId: number;
  subcategoryId?: number;
  occurredAt: string;
  note: string;
  merchant: string;
  source: string;
  status: string;
};

function jsonResponse(body: unknown, status = 200) {
  return new Response(JSON.stringify(body), {
    status,
    headers: { "Content-Type": "application/json" },
  });
}

function buildCategories(): ApiCategory[] {
  return [
    { id: 1, name: "餐饮", type: "expense", sortOrder: 1, isActive: true },
    { id: 2, name: "交通", type: "expense", sortOrder: 2, isActive: true },
    { id: 3, name: "工资", type: "income", sortOrder: 1, isActive: true },
    { id: 4, name: "账户互转", type: "transfer", sortOrder: 1, isActive: true },
    { id: 11, name: "餐饮-咖啡", type: "expense", parentId: 1, sortOrder: 1, isActive: true },
    { id: 12, name: "交通-打车", type: "expense", parentId: 2, sortOrder: 1, isActive: true },
    { id: 13, name: "工资-基本工资", type: "income", parentId: 3, sortOrder: 1, isActive: true },
    { id: 14, name: "账户互转-银行卡", type: "transfer", parentId: 4, sortOrder: 1, isActive: true },
  ];
}

function buildTransactions(): ApiTransaction[] {
  return [
    {
      id: 201,
      amount: 165.44,
      type: "expense",
      categoryId: 1,
      subcategoryId: 11,
      occurredAt: "2026-03-16T09:48:00Z",
      note: "",
      merchant: "",
      source: "manual",
      status: "confirmed",
    },
    {
      id: 202,
      amount: 50,
      type: "expense",
      categoryId: 2,
      subcategoryId: 12,
      occurredAt: "2026-03-11T10:47:00Z",
      note: "",
      merchant: "",
      source: "manual",
      status: "confirmed",
    },
    {
      id: 203,
      amount: 3200,
      type: "income",
      categoryId: 3,
      subcategoryId: 13,
      occurredAt: "2026-03-08T08:00:00Z",
      note: "",
      merchant: "",
      source: "manual",
      status: "confirmed",
    },
    {
      id: 204,
      amount: 88,
      type: "expense",
      categoryId: 1,
      subcategoryId: 11,
      occurredAt: "2026-03-18T00:00:00Z",
      note: "快捷支付",
      merchant: "便利店",
      source: "pdf_import",
      status: "confirmed",
    },
  ];
}

let categories: ApiCategory[] = [];
let transactions: ApiTransaction[] = [];
let fetchMock: ReturnType<typeof vi.fn>;

beforeEach(() => {
  categories = buildCategories();
  transactions = buildTransactions();

  fetchMock = vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
    const url = typeof input === "string" ? input : input.toString();
    const method = init?.method ?? "GET";

    if (url.includes("/api/categories") && method === "GET") {
      return jsonResponse(categories);
    }

    if (url.includes("/api/transactions") && method === "GET") {
      return jsonResponse(transactions);
    }

    if (url.includes("/api/transactions") && method === "POST") {
      const body = JSON.parse(String(init?.body)) as Omit<ApiTransaction, "id" | "status">;
      const created: ApiTransaction = {
        id: transactions.length + 1000,
        status: "confirmed",
        ...body,
      };
      transactions = [created, ...transactions];
      return jsonResponse(created, 201);
    }

    if (url.includes("/api/transactions/204") && method === "DELETE") {
      transactions = transactions.filter((item) => item.id !== 204);
      return new Response(null, { status: 204 });
    }

    throw new Error(`Unexpected fetch: ${method} ${url}`);
  });

  vi.stubGlobal("fetch", fetchMock);
});

afterEach(() => {
  vi.unstubAllGlobals();
});

describe("LedgerPage", () => {
  it("renders the redesigned ledger home screen", async () => {
    render(await HomePage({ searchParams: Promise.resolve({ month: "2026-03" }) }));

    expect(screen.getByText("日常账本")).toBeInTheDocument();
    expect(screen.getByText("2026年3月")).toBeInTheDocument();
    expect(screen.getByText("¥2,896.56")).toBeInTheDocument();
    expect(screen.getAllByText("餐饮-咖啡").length).toBeGreaterThan(0);
    expect(screen.getByLabelText("新增账目")).toBeInTheDocument();
    expect(fetchMock).toHaveBeenCalledWith(
      "http://127.0.0.1:8080/api/categories",
      expect.objectContaining({ cache: "no-store" }),
    );
    expect(fetchMock).toHaveBeenCalledWith(
      "http://127.0.0.1:8080/api/transactions",
      expect.objectContaining({ cache: "no-store" }),
    );
    expect(screen.getByRole("link", { name: "返回本月" })).toHaveAttribute(
      "href",
      `/?month=${getCurrentMonthParam()}`,
    );
    expect(screen.getByRole("link", { name: "previous month" })).toHaveAttribute(
      "href",
      "/?month=2026-02",
    );
    expect(screen.getByRole("link", { name: "next month" })).toHaveAttribute(
      "href",
      "/?month=2026-04",
    );
    expect(screen.getByRole("link", { name: "收支日历" })).toHaveAttribute(
      "href",
      "/calendar?month=2026-03",
    );
    expect(screen.getByRole("link", { name: "导入管理" })).toHaveAttribute("href", "/imports");
  });

  it("opens the manual entry sheet and appends a new ledger item locally", async () => {
    const user = userEvent.setup();

    render(await HomePage({ searchParams: Promise.resolve({ month: "2026-03" }) }));

    await user.click(screen.getByLabelText("新增账目"));

    expect(screen.getByRole("dialog", { name: "手工新增账单" })).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "支出" })).toBeInTheDocument();

    await user.click(screen.getByRole("button", { name: "餐饮" }));
    await user.click(screen.getByRole("button", { name: "餐饮-咖啡" }));

    await user.click(screen.getByRole("button", { name: "digit-1" }));
    await user.click(screen.getByRole("button", { name: "digit-2" }));
    await user.click(screen.getByRole("button", { name: "digit-decimal" }));
    await user.click(screen.getByRole("button", { name: "digit-5" }));
    await user.click(screen.getByRole("button", { name: "打开日期时间选择" }));
    fireEvent.change(screen.getByLabelText("选择记账时间"), {
      target: { value: "09:15" },
    });
    await user.click(screen.getByRole("button", { name: "确定日期时间" }));

    expect(screen.getByText("¥12.50")).toBeInTheDocument();

    await user.click(screen.getByRole("button", { name: "完成" }));

    expect(fetchMock).toHaveBeenCalledWith(
      "http://127.0.0.1:8080/api/transactions",
      expect.objectContaining({
        method: "POST",
        body: JSON.stringify({
          amount: 12.5,
          type: "expense",
          categoryId: 1,
          subcategoryId: 11,
          occurredAt: "2026-03-18T09:15:00Z",
          note: "",
          merchant: "",
          source: "manual",
        }),
      }),
    );
    expect(screen.queryByRole("dialog", { name: "手工新增账单" })).not.toBeInTheDocument();
    expect(screen.getAllByText("餐饮-咖啡").length).toBeGreaterThan(0);
    expect(screen.getByText("09:15")).toBeInTheDocument();
    expect(screen.getByText("-¥12.50")).toBeInTheDocument();
  });

  it("shows imported bank-statement records with a ledger-import time label", async () => {
    render(await HomePage({ searchParams: Promise.resolve({ month: "2026-03" }) }));

    expect(screen.getByText(/流水导入/)).toBeInTheDocument();
    expect(screen.getByText("-¥88.00")).toBeInTheDocument();
  });

  it("reveals a delete action on swipe and removes an imported record", async () => {
    const user = userEvent.setup();
    render(await HomePage({ searchParams: Promise.resolve({ month: "2026-03" }) }));

    const importedEntry = screen.getByText(/快捷支付/).closest("article");
    if (!importedEntry) {
      throw new Error("Expected imported entry card");
    }

    expect(screen.queryByRole("button", { name: "删除 快捷支付" })).not.toBeInTheDocument();

    fireEvent.mouseDown(importedEntry, { clientX: 220 });
    fireEvent.mouseMove(importedEntry, { clientX: 120 });
    fireEvent.mouseUp(importedEntry, { clientX: 120 });

    const deleteButton = await screen.findByRole("button", { name: "删除 快捷支付" });
    await user.click(deleteButton);

    await waitFor(() => {
      expect(fetchMock).toHaveBeenCalledWith(
        "http://127.0.0.1:8080/api/transactions/204",
        expect.objectContaining({ method: "DELETE" }),
      );
    });
    expect(screen.queryByText("-¥88.00")).not.toBeInTheDocument();
  });

  it("opens the custom date time picker and applies the confirmed date", async () => {
    const user = userEvent.setup();

    render(await HomePage({ searchParams: Promise.resolve({ month: "2026-03" }) }));

    await user.click(screen.getByLabelText("新增账目"));
    await user.click(screen.getByRole("button", { name: "餐饮" }));
    await user.click(screen.getByRole("button", { name: "餐饮-咖啡" }));
    await user.click(screen.getByRole("button", { name: "digit-8" }));

    await user.click(screen.getByRole("button", { name: "打开日期时间选择" }));

    expect(screen.getByRole("dialog", { name: "选择日期时间" })).toBeInTheDocument();

    await user.click(screen.getByRole("button", { name: "选择 2026-03-05" }));
    fireEvent.change(screen.getByLabelText("选择记账时间"), {
      target: { value: "18:07" },
    });
    await user.click(screen.getByRole("button", { name: "确定日期时间" }));

    expect(screen.getByRole("button", { name: "打开日期时间选择" })).toHaveTextContent(
      "03/05 18:07",
    );

    await user.click(screen.getByRole("button", { name: "完成" }));

    expect(screen.getByText("03/05")).toBeInTheDocument();
    expect(screen.getByText("18:07")).toBeInTheDocument();
    expect(screen.getByText("-¥8.00")).toBeInTheDocument();
  });

  it("switches to income categories and saves a positive ledger item", async () => {
    const user = userEvent.setup();

    render(await HomePage({ searchParams: Promise.resolve({ month: "2026-03" }) }));

    await user.click(screen.getByLabelText("新增账目"));
    await user.click(screen.getByRole("button", { name: "收入" }));

    expect(screen.getByRole("button", { name: "工资" })).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "红包" })).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: "餐饮" })).not.toBeInTheDocument();

    await user.click(screen.getByRole("button", { name: "工资" }));
    await user.click(screen.getByRole("button", { name: "工资-基本工资" }));
    await user.click(screen.getByRole("button", { name: "digit-3" }));
    await user.click(screen.getByRole("button", { name: "digit-0" }));
    await user.click(screen.getByRole("button", { name: "完成" }));

    expect(screen.getAllByText("工资-基本工资").length).toBeGreaterThan(0);
    expect(screen.getByText("+¥30.00")).toBeInTheDocument();
  });

  it("keeps submit actions disabled until amount and subcategory are selected", async () => {
    const user = userEvent.setup();

    render(await HomePage({ searchParams: Promise.resolve({ month: "2026-03" }) }));

    await user.click(screen.getByLabelText("新增账目"));

    expect(screen.getByRole("button", { name: "保存再记" })).toBeDisabled();
    expect(screen.getByRole("button", { name: "完成" })).toBeDisabled();
    expect(screen.getByText("请选择二级分类并填写金额后再保存")).toBeInTheDocument();

    await user.click(screen.getByRole("button", { name: "餐饮" }));
    await user.click(screen.getByRole("button", { name: "餐饮-咖啡" }));
    await user.click(screen.getByRole("button", { name: "digit-2" }));

    expect(screen.getByRole("button", { name: "保存再记" })).toBeEnabled();
    expect(screen.getByRole("button", { name: "完成" })).toBeEnabled();
    expect(
      screen.queryByText("请选择二级分类并填写金额后再保存"),
    ).not.toBeInTheDocument();
  });

  it("falls back to an empty ledger when the backend response is unavailable", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn(async (input: RequestInfo | URL) => {
        const url = typeof input === "string" ? input : input.toString();

        if (url.includes("/api/categories")) {
          return jsonResponse({});
        }

        throw new Error("connect ECONNREFUSED 127.0.0.1:8080");
      }),
    );

    render(await HomePage({ searchParams: Promise.resolve({ month: "2026-03" }) }));

    expect(screen.getByText("当前月份暂无账目")).toBeInTheDocument();
    expect(screen.getAllByText("¥0.00").length).toBeGreaterThan(0);
  });
});

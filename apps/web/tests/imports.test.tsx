import React from "react";
import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

import ImportsPage from "../app/imports/page";

type ImportBatchItem = {
  id: number;
  status: string;
  entryDate: string;
  amount: number;
  summary: string;
  counterparty: string;
  categoryId?: number;
  subcategoryId?: number;
  transactionId?: number;
  matchedTransactionId?: number;
};

type ImportBatch = {
  id: number;
  fileName: string;
  bank: string;
  accountMask: string;
  periodStart: string;
  periodEnd: string;
  status: string;
  importedCount: number;
  skippedWealthCount: number;
  skippedDuplicateCount: number;
  skippedUnmappedCount: number;
  matchedRefundReversalCount: number;
  importedUnmatchedRefundCount: number;
  createdAt: string;
  items: ImportBatchItem[];
};

type Category = {
  id: number;
  name: string;
  type: string;
  parentId?: number;
  sortOrder: number;
  isActive: boolean;
};

function jsonResponse(body: unknown, status = 200) {
  return new Response(JSON.stringify(body), {
    status,
    headers: { "Content-Type": "application/json" },
  });
}

const initialBatch: ImportBatch = {
  id: 1,
  fileName: "cmb-statement-sample.pdf",
  bank: "cmb",
  accountMask: "6214********5823",
  periodStart: "2026-03-01",
  periodEnd: "2026-03-31",
  status: "draft",
  importedCount: 0,
  skippedWealthCount: 1,
  skippedDuplicateCount: 0,
  skippedUnmappedCount: 1,
  matchedRefundReversalCount: 0,
  importedUnmatchedRefundCount: 0,
  createdAt: "2026-04-16T00:00:00Z",
  items: [
    {
      id: 1,
      status: "ready",
      entryDate: "2026-03-02",
      amount: 1800,
      summary: "转账汇款",
      counterparty: "陈丹燕",
      categoryId: 101,
      subcategoryId: 104,
    },
    {
      id: 2,
      status: "ready_refund",
      entryDate: "2026-03-03",
      amount: 25,
      summary: "快捷退款",
      counterparty: "深圳市福田区莲花街道叶客八刀汤客",
      categoryId: 201,
      subcategoryId: 202,
    },
    { id: 3, status: "skipped_wealth", entryDate: "2026-03-04", amount: 3000, summary: "朝朝宝转入", counterparty: "招银理财有限责任公司" },
    {
      id: 4,
      status: "skipped_unmapped",
      entryDate: "2026-03-05",
      amount: 8059.67,
      summary: "还款",
      counterparty: "手机银行还款",
      reason: "暂不支持的信用卡交易类型：还款",
    },
  ],
};

const categories: Category[] = [
  { id: 101, name: "银行账单支出", type: "expense", sortOrder: 1, isActive: true },
  { id: 102, name: "消费", type: "expense", parentId: 101, sortOrder: 1, isActive: true },
  { id: 103, name: "购物", type: "expense", sortOrder: 2, isActive: true },
  { id: 104, name: "转账汇款", type: "expense", parentId: 101, sortOrder: 2, isActive: true },
  { id: 105, name: "购物-日常", type: "expense", parentId: 103, sortOrder: 1, isActive: true },
  { id: 201, name: "银行账单收入", type: "income", sortOrder: 3, isActive: true },
  { id: 202, name: "快捷退款", type: "income", parentId: 201, sortOrder: 1, isActive: true },
];

describe("ImportsPage", () => {
  let fetchMock: ReturnType<typeof vi.fn>;
  let confirmMock: ReturnType<typeof vi.fn>;

  beforeEach(() => {
    confirmMock = vi.fn(() => true);
    fetchMock = vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      const url = typeof input === "string" ? input : input.toString();
      const method = init?.method ?? "GET";

      if (url.includes("/api/imports/1") && method === "GET") {
        return jsonResponse(initialBatch);
      }

      if (url.includes("/api/categories") && method === "GET") {
        return jsonResponse(categories);
      }

      if (url.includes("/api/imports") && method === "GET") {
        return jsonResponse([initialBatch]);
      }

      if (url.includes("/api/imports/upload") && method === "POST") {
        return jsonResponse(
          {
            ...initialBatch,
            id: 2,
            fileName: "wechat-bill.xlsx",
            bank: "wechat",
            skippedDuplicateCount: 0,
          },
          201,
        );
      }

      if (url.includes("/api/imports/1/items/1") && method === "PATCH") {
        return jsonResponse({
          ...initialBatch,
          items: initialBatch.items.map((item) =>
            item.id === 1 ? { ...item, counterparty: "已编辑商户", categoryId: 103 } : item,
          ),
        });
      }

      if (url.includes("/api/imports/1/items/2") && method === "DELETE") {
        return jsonResponse({
          ...initialBatch,
          items: initialBatch.items.filter((item) => item.id !== 2),
        });
      }

      if (url.includes("/api/imports/1") && method === "DELETE") {
        return new Response(null, { status: 204 });
      }

      if (url.includes("/api/imports/1/commit") && method === "POST") {
        const payload = JSON.parse(String(init?.body ?? "{}")) as { itemIds?: number[] };

        if (JSON.stringify(payload.itemIds ?? []) === JSON.stringify([2])) {
          return jsonResponse({
            ...initialBatch,
            status: "draft",
            importedCount: 0,
            matchedRefundReversalCount: 1,
            items: [
              initialBatch.items[0],
              { ...initialBatch.items[1], status: "matched_refund_reversal", matchedTransactionId: 1002 },
              initialBatch.items[2],
              initialBatch.items[3],
            ],
          });
        }

        return jsonResponse({
          ...initialBatch,
          status: "completed",
          importedCount: 1,
          matchedRefundReversalCount: 0,
          items: [
            { ...initialBatch.items[0], status: "imported", transactionId: 1001 },
            initialBatch.items[2],
            initialBatch.items[3],
          ],
        });
      }

      throw new Error(`Unexpected fetch: ${method} ${url}`);
    });

    vi.stubGlobal("fetch", fetchMock);
    vi.stubGlobal("confirm", confirmMock);
  });

  afterEach(() => {
    vi.unstubAllGlobals();
  });

  it("renders the import management page and batch details", async () => {
    render(await ImportsPage());

    expect(screen.getByText("导入管理")).toBeInTheDocument();
    expect(screen.getAllByText("cmb-statement-sample.pdf").length).toBeGreaterThan(0);
    expect(screen.getByText("来源：招商银行")).toBeInTheDocument();
    expect(screen.getAllByText("待入库").length).toBeGreaterThan(0);
    expect(screen.getByText("确认入库")).toBeInTheDocument();
    expect(screen.getByText("待入库记录")).toBeInTheDocument();
    expect(screen.getByDisplayValue("陈丹燕")).toBeInTheDocument();
    expect(screen.getByRole("combobox", { name: "第 1 条类别" })).toBeInTheDocument();
    expect(screen.getByText("理财忽略")).toBeInTheDocument();
    expect(screen.getByText("暂不支持的信用卡交易类型：还款")).toBeInTheDocument();
  });

  it("uploads an xlsx file through the generic import endpoint", async () => {
    const user = userEvent.setup();
    render(await ImportsPage());

    const file = new File(["sample xlsx"], "wechat-bill.xlsx", {
      type: "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
    });
    await user.upload(screen.getByLabelText("选择账单文件"), file);
    await user.click(screen.getByRole("button", { name: "开始导入" }));

    await waitFor(() => {
      expect(fetchMock).toHaveBeenCalledWith(
        "http://127.0.0.1:8080/api/imports/upload",
        expect.objectContaining({ method: "POST" }),
      );
    });

    expect(screen.getAllByText("wechat-bill.xlsx").length).toBeGreaterThan(0);
    expect(screen.getByText("来源：微信支付")).toBeInTheDocument();
    expect(screen.getAllByText("待入库").length).toBeGreaterThan(0);
  });

  it("filters draft items by date range and commits only filtered ready items", async () => {
    const user = userEvent.setup();
    render(await ImportsPage());

    await user.type(screen.getByLabelText("开始日期"), "2026-03-03");
    await user.type(screen.getByLabelText("结束日期"), "2026-03-04");

    expect(screen.queryByDisplayValue("陈丹燕")).not.toBeInTheDocument();
    expect(screen.getByDisplayValue("深圳市福田区莲花街道叶客八刀汤客")).toBeInTheDocument();
    expect(screen.getByDisplayValue("招银理财有限责任公司")).toBeInTheDocument();
    expect(screen.getByText("当前筛选范围内可提交 1 条")).toBeInTheDocument();

    await user.click(screen.getByRole("button", { name: "确认入库" }));

    await waitFor(() => {
      expect(fetchMock).toHaveBeenCalledWith(
        "http://127.0.0.1:8080/api/imports/1/commit",
        expect.objectContaining({
          method: "POST",
          body: JSON.stringify({ itemIds: [2] }),
        }),
      );
    });
  });

  it("edits deletes and commits draft items", async () => {
    const user = userEvent.setup();
    render(await ImportsPage());

    const counterpartyInput = screen.getByDisplayValue("陈丹燕");
    await user.clear(counterpartyInput);
    await user.type(counterpartyInput, "已编辑商户");
    await user.selectOptions(screen.getByRole("combobox", { name: "第 1 条类别" }), "root-103");
    await user.click(screen.getByRole("button", { name: "保存第 1 条" }));

    await waitFor(() => {
      expect(fetchMock).toHaveBeenCalledWith(
        "http://127.0.0.1:8080/api/imports/1/items/1",
        expect.objectContaining({ method: "PATCH" }),
      );
    });
    expect(screen.getByDisplayValue("已编辑商户")).toBeInTheDocument();
    const patchCall = fetchMock.mock.calls.find(
      ([url, init]) => url === "http://127.0.0.1:8080/api/imports/1/items/1" && init?.method === "PATCH",
    );
    expect(patchCall).toBeTruthy();
    expect(JSON.parse(String(patchCall?.[1]?.body))).toMatchObject({
      counterparty: "已编辑商户",
      categoryId: 103,
    });
    expect(JSON.parse(String(patchCall?.[1]?.body)).subcategoryId).toBeUndefined();

    await user.click(screen.getByRole("button", { name: "删除第 2 条" }));
    await waitFor(() => {
      expect(fetchMock).toHaveBeenCalledWith(
        "http://127.0.0.1:8080/api/imports/1/items/2",
        expect.objectContaining({ method: "DELETE" }),
      );
    });
    expect(screen.queryByDisplayValue("深圳市福田区莲花街道叶客八刀汤客")).not.toBeInTheDocument();

    await user.click(screen.getByRole("button", { name: "确认入库" }));
    await waitFor(() => {
      expect(fetchMock).toHaveBeenCalledWith(
        "http://127.0.0.1:8080/api/imports/1/commit",
        expect.objectContaining({ method: "POST" }),
      );
    });
    const commitCall = fetchMock.mock.calls.find(
      ([url, init]) => url === "http://127.0.0.1:8080/api/imports/1/commit" && init?.method === "POST",
    );
    expect(commitCall).toBeTruthy();
    expect(JSON.parse(String(commitCall?.[1]?.body))).toEqual({ itemIds: [1] });
    expect(screen.getAllByText("成功导入 1").length).toBeGreaterThan(0);
  });

  it("deletes the current draft batch from the imports page", async () => {
    const user = userEvent.setup();
    render(await ImportsPage());

    await user.click(screen.getByRole("button", { name: "删除批次" }));

    expect(confirmMock).toHaveBeenCalledWith("确认删除当前导入批次吗？");
    await waitFor(() => {
      expect(fetchMock).toHaveBeenCalledWith(
        "http://127.0.0.1:8080/api/imports/1",
        expect.objectContaining({ method: "DELETE" }),
      );
    });

    expect(screen.getByText("暂无导入批次")).toBeInTheDocument();
    expect(screen.queryByText("cmb-statement-sample.pdf")).not.toBeInTheDocument();
  });

  it("preserves unsaved local category selection when other rows change", async () => {
    const user = userEvent.setup();
    render(await ImportsPage());

    const firstCategorySelect = screen.getByRole("combobox", { name: "第 1 条类别" });
    await user.selectOptions(firstCategorySelect, "root-103");
    expect(screen.getByRole("combobox", { name: "第 1 条类别" })).toHaveValue("root-103");

    await user.click(screen.getByRole("button", { name: "删除第 2 条" }));

    await waitFor(() => {
      expect(fetchMock).toHaveBeenCalledWith(
        "http://127.0.0.1:8080/api/imports/1/items/2",
        expect.objectContaining({ method: "DELETE" }),
      );
    });

    expect(screen.getByRole("combobox", { name: "第 1 条类别" })).toHaveValue("root-103");
  });
});

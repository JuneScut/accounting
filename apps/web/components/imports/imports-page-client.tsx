"use client";

import Link from "next/link";
import React from "react";

import type { ApiCategory, ApiImportBatch, ApiImportBatchItem } from "../../lib/api";
import {
  commitImportBatchRequest,
  deleteImportBatchRequest,
  deleteImportBatchItemRequest,
  getImportBatchRequest,
  updateImportBatchItemRequest,
  uploadImportFileRequest,
} from "../../lib/api";

type DraftValues = Record<
  number,
  Pick<ApiImportBatchItem, "entryDate" | "amount" | "summary" | "counterparty" | "categoryId" | "subcategoryId">
>;

type CategoryGroup = {
  id: number;
  label: string;
  options: Array<{
    label: string;
    value: string;
  }>;
};

function itemStatusLabel(status: ApiImportBatchItem["status"]) {
  switch (status) {
    case "ready":
      return "待入库";
    case "ready_refund":
      return "退款待匹配";
    case "imported":
      return "成功导入";
    case "skipped_wealth":
      return "理财忽略";
    case "skipped_duplicate":
      return "重复跳过";
    case "skipped_unmapped":
      return "未映射";
    case "matched_refund_reversal":
      return "已匹配并冲销退款";
    case "imported_unmatched_refund":
      return "未匹配，已作为退款入库";
    default:
      return status;
  }
}

function batchStatusLabel(status: ApiImportBatch["status"]) {
  return status === "draft" ? "待入库" : "已入库";
}

function batchSourceLabel(bank: ApiImportBatch["bank"]) {
  switch (bank) {
    case "cmb":
      return "招商银行";
    case "wechat":
      return "微信支付";
    default:
      return bank || "未知来源";
  }
}

function buildDraftValues(items: ApiImportBatchItem[] | undefined): DraftValues {
  return Object.fromEntries(
    (items ?? []).map((item) => [
      item.id,
      buildDraftValue(item),
    ]),
  );
}

function buildDraftValue(
  item: ApiImportBatchItem,
): Pick<ApiImportBatchItem, "entryDate" | "amount" | "summary" | "counterparty" | "categoryId" | "subcategoryId"> {
  return {
    entryDate: item.entryDate,
    amount: item.amount,
    summary: item.summary,
    counterparty: item.counterparty,
    categoryId: item.categoryId,
    subcategoryId: item.subcategoryId,
  };
}

function mergeDraftValues(current: DraftValues, items: ApiImportBatchItem[] | undefined): DraftValues {
  return Object.fromEntries(
    (items ?? []).map((item) => [item.id, current[item.id] ?? buildDraftValue(item)]),
  );
}

function buildCategoryGroups(categories: ApiCategory[]): CategoryGroup[] {
  const activeCategories = categories.filter((category) => category.isActive);
  const roots = [...activeCategories]
    .filter((category) => category.parentId == null)
    .sort((left, right) => left.sortOrder - right.sortOrder || left.id - right.id);
  const childrenByParent = new Map<number, ApiCategory[]>();

  for (const category of activeCategories) {
    if (category.parentId == null) {
      continue;
    }

    const siblings = childrenByParent.get(category.parentId) ?? [];
    siblings.push(category);
    childrenByParent.set(category.parentId, siblings);
  }

  return roots.map((root) => ({
    id: root.id,
    label: root.name,
    options: [
      { label: root.name, value: `root-${root.id}` },
      ...[...(childrenByParent.get(root.id) ?? [])]
        .sort((left, right) => left.sortOrder - right.sortOrder || left.id - right.id)
        .map((child) => ({
          label: `${root.name} / ${child.name}`,
          value: `child-${root.id}-${child.id}`,
        })),
    ],
  }));
}

function encodeCategoryValue(categoryId?: number, subcategoryId?: number) {
  if (!categoryId) {
    return "";
  }
  if (subcategoryId) {
    return `child-${categoryId}-${subcategoryId}`;
  }
  return `root-${categoryId}`;
}

function decodeCategoryValue(value: string) {
  if (!value) {
    return {
      categoryId: undefined,
      subcategoryId: undefined,
    };
  }

  const [kind, rawCategoryId, rawSubcategoryId] = value.split("-");
  const categoryId = Number(rawCategoryId);
  const subcategoryId = rawSubcategoryId ? Number(rawSubcategoryId) : undefined;

  if (kind === "root" && Number.isFinite(categoryId)) {
    return {
      categoryId,
      subcategoryId: undefined,
    };
  }

  if (kind === "child" && Number.isFinite(categoryId) && Number.isFinite(subcategoryId)) {
    return {
      categoryId,
      subcategoryId,
    };
  }

  return {
    categoryId: undefined,
    subcategoryId: undefined,
  };
}

export function ImportsPageClient({
  initialBatches,
  initialSelectedBatch,
  categories,
}: {
  initialBatches: ApiImportBatch[];
  initialSelectedBatch: ApiImportBatch | null;
  categories: ApiCategory[];
}) {
  const [batches, setBatches] = React.useState(initialBatches);
  const [selectedBatch, setSelectedBatch] = React.useState<ApiImportBatch | null>(initialSelectedBatch);
  const [draftValues, setDraftValues] = React.useState<DraftValues>(() =>
    buildDraftValues(initialSelectedBatch?.items),
  );
  const [isUploading, setIsUploading] = React.useState(false);
  const [isCommitting, setIsCommitting] = React.useState(false);
  const [isDeletingBatch, setIsDeletingBatch] = React.useState(false);
  const [busyItemId, setBusyItemId] = React.useState<number | null>(null);
  const [error, setError] = React.useState<string | null>(null);
  const [selectedFile, setSelectedFile] = React.useState<File | null>(null);
  const [filterStartDate, setFilterStartDate] = React.useState("");
  const [filterEndDate, setFilterEndDate] = React.useState("");
  const categoryGroups = React.useMemo(() => buildCategoryGroups(categories), [categories]);

  const syncBatch = React.useCallback((batch: ApiImportBatch) => {
    setSelectedBatch(batch);
    setBatches((current) => [batch, ...current.filter((item) => item.id !== batch.id)]);
    setDraftValues((current) => mergeDraftValues(current, batch.items));
  }, []);

  const selectBatch = React.useCallback(
    async (batch: ApiImportBatch) => {
      if (batch.items && batch.items.length > 0) {
        syncBatch(batch);
        return;
      }

      try {
        const detail = await getImportBatchRequest(batch.id);
        syncBatch(detail);
      } catch (loadError) {
        console.error(loadError);
        setError("导入批次详情加载失败");
      }
    },
    [syncBatch],
  );

  const handleUpload = async () => {
    if (!selectedFile || isUploading) {
      return;
    }

    setIsUploading(true);
    setError(null);
    try {
      const createdBatch = await uploadImportFileRequest(selectedFile);
      syncBatch(createdBatch);
      setSelectedFile(null);
    } catch (uploadError) {
      console.error(uploadError);
      setError("导入失败，请确认文件格式是否正确");
    } finally {
      setIsUploading(false);
    }
  };

  const handleSaveItem = async (itemId: number) => {
    if (!selectedBatch) {
      return;
    }

    setBusyItemId(itemId);
    setError(null);
    try {
      const nextBatch = await updateImportBatchItemRequest(selectedBatch.id, itemId, draftValues[itemId]);
      syncBatch(nextBatch);
    } catch (saveError) {
      console.error(saveError);
      setError("保存明细失败");
    } finally {
      setBusyItemId(null);
    }
  };

  const handleDeleteItem = async (itemId: number) => {
    if (!selectedBatch) {
      return;
    }

    setBusyItemId(itemId);
    setError(null);
    try {
      const nextBatch = await deleteImportBatchItemRequest(selectedBatch.id, itemId);
      syncBatch(nextBatch);
    } catch (deleteError) {
      console.error(deleteError);
      setError("删除明细失败");
    } finally {
      setBusyItemId(null);
    }
  };

  const handleDeleteBatch = async () => {
    if (!selectedBatch || selectedBatch.status !== "draft" || isDeletingBatch) {
      return;
    }

    if (!window.confirm("确认删除当前导入批次吗？")) {
      return;
    }

    const deletedBatchId = selectedBatch.id;
    const remainingBatches = batches.filter((batch) => batch.id !== deletedBatchId);

    setIsDeletingBatch(true);
    setError(null);
    try {
      await deleteImportBatchRequest(deletedBatchId);
      setBatches(remainingBatches);
      setFilterStartDate("");
      setFilterEndDate("");

      if (remainingBatches.length === 0) {
        setSelectedBatch(null);
        setDraftValues({});
        return;
      }

      setSelectedBatch(null);
      setDraftValues({});
      await selectBatch(remainingBatches[0]);
    } catch (deleteError) {
      console.error(deleteError);
      setError("删除批次失败");
    } finally {
      setIsDeletingBatch(false);
    }
  };

  const handleCommit = async () => {
    if (!selectedBatch || selectedBatch.status !== "draft" || isCommitting) {
      return;
    }

    if (hasInvalidDateRange) {
      setError("开始日期不能晚于结束日期");
      return;
    }
    if (committableItemIds.length === 0) {
      setError("当前筛选范围内没有可入库记录");
      return;
    }

    setIsCommitting(true);
    setError(null);
    try {
      const nextBatch = await commitImportBatchRequest(selectedBatch.id, committableItemIds);
      syncBatch(nextBatch);
    } catch (commitError) {
      console.error(commitError);
      setError("提交入库失败");
    } finally {
      setIsCommitting(false);
    }
  };

  const hasInvalidDateRange =
    filterStartDate !== "" && filterEndDate !== "" && filterStartDate > filterEndDate;
  const visibleItems = React.useMemo(
    () =>
      (selectedBatch?.items ?? []).filter((item) => {
        if (filterStartDate !== "" && item.entryDate < filterStartDate) {
          return false;
        }
        if (filterEndDate !== "" && item.entryDate > filterEndDate) {
          return false;
        }
        return true;
      }),
    [filterEndDate, filterStartDate, selectedBatch],
  );
  const pendingVisibleItems = React.useMemo(
    () => visibleItems.filter((item) => item.status === "ready" || item.status === "ready_refund"),
    [visibleItems],
  );
  const committableItemIds = pendingVisibleItems.map((item) => item.id);

  return (
    <main className="imports-admin-page">
      <section className="imports-admin-shell">
        <header className="imports-admin-header">
          <div>
            <p className="imports-admin-kicker">Import Console</p>
            <h1>导入管理</h1>
            <p>账单文件会先解析成草稿批次，支持先调整类别与字段，再确认入库。</p>
          </div>
          <Link href="/" className="imports-admin-backlink">
            返回账本
          </Link>
        </header>

        <section className="imports-admin-upload">
          <div>
            <h2>上传账单文件</h2>
            <p>当前支持招商银行 PDF 和微信支付 XLSX。上传后不会立即写库，而是进入待处理批次。</p>
          </div>
          <div className="imports-admin-upload-actions">
            <label className="imports-file-field">
              <span>选择账单文件</span>
              <input
                aria-label="选择账单文件"
                type="file"
                accept="application/pdf,.xlsx,application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
                onChange={(event) => {
                  setSelectedFile(event.target.files?.[0] ?? null);
                }}
              />
            </label>
            <button
              type="button"
              className="imports-primary-button"
              onClick={handleUpload}
              disabled={!selectedFile || isUploading}
            >
              {isUploading ? "解析中..." : "开始导入"}
            </button>
          </div>
        </section>

        <section className="imports-admin-grid">
          <aside className="imports-admin-panel imports-admin-batches">
            <div className="imports-section-head">
              <div>
                <p className="asset-eyebrow">Batches</p>
                <h2>导入批次</h2>
              </div>
            </div>
            <div className="imports-batch-list">
              {batches.map((batch) => (
                <button
                  key={batch.id}
                  type="button"
                  className={`imports-batch-item${selectedBatch?.id === batch.id ? " is-active" : ""}`}
                  onClick={() => {
                    void selectBatch(batch);
                  }}
                >
                  <div>
                    <div className="imports-batch-title-row">
                      <strong>{batch.fileName}</strong>
                      <span className={`imports-batch-state status-${batch.status}`}>{batchStatusLabel(batch.status)}</span>
                    </div>
                    <p>来源：{batchSourceLabel(batch.bank)}</p>
                    <p>
                      {batch.periodStart} 至 {batch.periodEnd}
                    </p>
                  </div>
                  <div className="imports-batch-metrics">
                    <span>成功导入 {batch.importedCount}</span>
                    <span>重复跳过 {batch.skippedDuplicateCount}</span>
                  </div>
                </button>
              ))}
            </div>
          </aside>

          <section className="imports-admin-panel imports-admin-detail">
            {selectedBatch ? (
              <>
                <div className="imports-detail-header">
                  <div>
                    <p className="asset-eyebrow">Batch Detail</p>
                    <h2>{selectedBatch.fileName}</h2>
                    <p className="imports-detail-caption">
                      当前状态：<strong>{batchStatusLabel(selectedBatch.status)}</strong>
                    </p>
                  </div>
                  {selectedBatch.status === "draft" ? (
                    <div className="imports-detail-actions">
                      <button
                        type="button"
                        className="imports-primary-button"
                        onClick={handleCommit}
                        disabled={isCommitting || isDeletingBatch || hasInvalidDateRange || pendingVisibleItems.length === 0}
                      >
                        {isCommitting ? "入库中..." : "确认入库"}
                      </button>
                      <button
                        type="button"
                        className="imports-danger-button"
                        onClick={() => {
                          void handleDeleteBatch();
                        }}
                        disabled={isDeletingBatch || isCommitting}
                      >
                        {isDeletingBatch ? "删除中..." : "删除批次"}
                      </button>
                    </div>
                  ) : null}
                </div>

                <div className="imports-summary-grid">
                  <div className="imports-summary-chip">成功导入 {selectedBatch.importedCount}</div>
                  <div className="imports-summary-chip">理财忽略 {selectedBatch.skippedWealthCount}</div>
                  <div className="imports-summary-chip">重复跳过 {selectedBatch.skippedDuplicateCount}</div>
                  <div className="imports-summary-chip">未映射 {selectedBatch.skippedUnmappedCount}</div>
                  <div className="imports-summary-chip">已匹配并冲销退款 {selectedBatch.matchedRefundReversalCount}</div>
                  <div className="imports-summary-chip">
                    未匹配、已作为退款入库 {selectedBatch.importedUnmatchedRefundCount}
                  </div>
                </div>

                {selectedBatch.status === "draft" ? (
                  <>
                    <div className="imports-draft-toolbar">
                      <strong>待入库记录</strong>
                      <span>当前筛选范围内可提交 {pendingVisibleItems.length} 条</span>
                    </div>
                    <div className="imports-draft-toolbar">
                      <label>
                        开始日期
                        <input
                          aria-label="开始日期"
                          type="date"
                          value={filterStartDate}
                          onChange={(event) => {
                            setFilterStartDate(event.target.value);
                          }}
                        />
                      </label>
                      <label>
                        结束日期
                        <input
                          aria-label="结束日期"
                          type="date"
                          value={filterEndDate}
                          onChange={(event) => {
                            setFilterEndDate(event.target.value);
                          }}
                        />
                      </label>
                    </div>
                    <div className="imports-draft-table">
                      {visibleItems.map((item, index) => {
                        const currentDraft = draftValues[item.id] ?? {
                          entryDate: item.entryDate,
                          amount: item.amount,
                          summary: item.summary,
                          counterparty: item.counterparty,
                          categoryId: item.categoryId,
                          subcategoryId: item.subcategoryId,
                        };

                        return (
                          <article key={item.id} className="imports-draft-row">
                            <div className="imports-draft-fields">
                              <label>
                                日期
                                <input
                                  value={currentDraft.entryDate}
                                  onChange={(event) => {
                                    setDraftValues((current) => ({
                                      ...current,
                                      [item.id]: {
                                        ...currentDraft,
                                        entryDate: event.target.value,
                                      },
                                    }));
                                  }}
                                />
                              </label>
                              <label>
                                金额
                                <input
                                  type="number"
                                  step="0.01"
                                  value={currentDraft.amount}
                                  onChange={(event) => {
                                    setDraftValues((current) => ({
                                      ...current,
                                      [item.id]: {
                                        ...currentDraft,
                                        amount: Number(event.target.value),
                                      },
                                    }));
                                  }}
                                />
                              </label>
                              <label>
                                摘要
                                <input
                                  value={currentDraft.summary}
                                  onChange={(event) => {
                                    setDraftValues((current) => ({
                                      ...current,
                                      [item.id]: {
                                        ...currentDraft,
                                        summary: event.target.value,
                                      },
                                    }));
                                  }}
                                />
                              </label>
                              <label className="is-wide">
                                类别
                                <select
                                  aria-label={`第 ${index + 1} 条类别`}
                                  className="imports-draft-select"
                                  value={encodeCategoryValue(currentDraft.categoryId, currentDraft.subcategoryId)}
                                  onChange={(event) => {
                                    const nextCategory = decodeCategoryValue(event.target.value);

                                    setDraftValues((current) => ({
                                      ...current,
                                      [item.id]: {
                                        ...currentDraft,
                                        categoryId: nextCategory.categoryId,
                                        subcategoryId: nextCategory.subcategoryId,
                                      },
                                    }));
                                  }}
                                >
                                  <option value="">请选择类别</option>
                                  {categoryGroups.map((group) => (
                                    <optgroup key={group.id} label={group.label}>
                                      {group.options.map((option) => (
                                        <option key={option.value} value={option.value}>
                                          {option.label}
                                        </option>
                                      ))}
                                    </optgroup>
                                  ))}
                                </select>
                              </label>
                              <label className="is-wide">
                                对手信息
                                <input
                                  value={currentDraft.counterparty}
                                  onChange={(event) => {
                                    setDraftValues((current) => ({
                                      ...current,
                                      [item.id]: {
                                        ...currentDraft,
                                        counterparty: event.target.value,
                                      },
                                    }));
                                  }}
                                />
                              </label>
                            </div>
                            <div className="imports-draft-actions">
                              <span className={`imports-status-tag status-${item.status}`}>{itemStatusLabel(item.status)}</span>
                              {item.reason ? <p className="imports-item-reason">{item.reason}</p> : null}
                              <button
                                type="button"
                                className="imports-secondary-button"
                                onClick={() => {
                                  void handleSaveItem(item.id);
                                }}
                                disabled={busyItemId === item.id}
                                aria-label={`保存第 ${index + 1} 条`}
                              >
                                保存
                              </button>
                              <button
                                type="button"
                                className="imports-danger-button"
                                onClick={() => {
                                  void handleDeleteItem(item.id);
                                }}
                                disabled={busyItemId === item.id}
                                aria-label={`删除第 ${index + 1} 条`}
                              >
                                删除
                              </button>
                            </div>
                          </article>
                        );
                      })}
                    </div>
                  </>
                ) : (
                  <div className="imports-detail-table">
                    {visibleItems.map((item) => (
                      <article key={item.id} className="imports-detail-row">
                        <div>
                          <strong>{item.summary}</strong>
                          <p>{item.counterparty || "无对手信息"}</p>
                          {item.reason ? <p className="imports-item-reason">{item.reason}</p> : null}
                        </div>
                        <div className="imports-detail-meta">
                          <span className={`imports-status-tag status-${item.status}`}>{itemStatusLabel(item.status)}</span>
                        </div>
                      </article>
                    ))}
                  </div>
                )}
              </>
            ) : (
              <div className="imports-empty-state">暂无导入批次</div>
            )}
          </section>
        </section>

        {error ? <p className="imports-error-text">{error}</p> : null}
      </section>
    </main>
  );
}

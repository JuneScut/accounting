"use client";

import React from "react";

import type { LedgerEntry } from "../../lib/types";
import { renderLedgerIcon } from "../mobile/icons";

const SWIPE_ACTION_WIDTH = 92;
const SWIPE_THRESHOLD = 60;

export function LedgerEntryCard({
  entry,
  onDelete,
}: {
  entry: LedgerEntry;
  onDelete?: (entry: LedgerEntry) => Promise<void> | void;
}) {
  const startXRef = React.useRef<number | null>(null);
  const dragOffsetRef = React.useRef(0);
  const [dragOffset, setDragOffset] = React.useState(0);
  const [isOpen, setIsOpen] = React.useState(false);
  const [isDeleting, setIsDeleting] = React.useState(false);
  const canDelete = Boolean(onDelete && entry.transactionId);
  const showDeleteAction = canDelete && (isOpen || dragOffset < 0);
  const translateX = canDelete ? (isOpen ? -SWIPE_ACTION_WIDTH : dragOffset) : 0;

  const resetDrag = React.useCallback(() => {
    startXRef.current = null;
    dragOffsetRef.current = 0;
    setDragOffset(0);
  }, []);

  const handleDragStart = (clientX: number) => {
    if (!canDelete) {
      return;
    }
    startXRef.current = clientX;
  };

  const handleDragMove = (clientX: number) => {
    if (!canDelete || startXRef.current === null) {
      return;
    }

    const delta = clientX - startXRef.current;
    if (delta > 16) {
      setIsOpen(false);
      dragOffsetRef.current = 0;
      setDragOffset(0);
      return;
    }

    dragOffsetRef.current = Math.max(delta, -SWIPE_ACTION_WIDTH);
    setDragOffset(dragOffsetRef.current);
  };

  const handleDragEnd = (clientX: number) => {
    if (!canDelete || startXRef.current === null) {
      return;
    }

    const delta = clientX - startXRef.current;
    setIsOpen(delta <= -SWIPE_THRESHOLD || dragOffsetRef.current <= -SWIPE_THRESHOLD);
    resetDrag();
  };

  const handleDelete = async () => {
    if (!canDelete || !onDelete) {
      return;
    }

    setIsDeleting(true);
    try {
      await onDelete(entry);
    } finally {
      setIsDeleting(false);
      setIsOpen(false);
    }
  };

  return (
    <div className={`ledger-swipe-row${isOpen ? " is-open" : ""}`}>
      {showDeleteAction ? (
        <button
          type="button"
          className="ledger-swipe-delete"
          onClick={() => {
            void handleDelete();
          }}
          disabled={isDeleting}
          aria-label={`删除 ${entry.note ?? entry.category}`}
        >
          删除
        </button>
      ) : null}
      <article
        className="ledger-entry-card"
        style={{ transform: `translateX(${translateX}px)` }}
        onPointerDown={(event) => {
          handleDragStart(event.clientX);
        }}
        onPointerMove={(event) => {
          handleDragMove(event.clientX);
        }}
        onPointerUp={(event) => {
          handleDragEnd(event.clientX);
        }}
        onPointerCancel={resetDrag}
        onMouseDown={(event) => {
          handleDragStart(event.clientX);
        }}
        onMouseMove={(event) => {
          handleDragMove(event.clientX);
        }}
        onMouseUp={(event) => {
          handleDragEnd(event.clientX);
        }}
        onMouseLeave={resetDrag}
      >
        <div className={`ledger-entry-icon tone-${entry.tone}`}>{renderLedgerIcon(entry.icon)}</div>
        <div className="ledger-entry-meta">
          <h3>{entry.category}</h3>
          <p>{entry.note ? `${entry.time} · ${entry.note}` : entry.time}</p>
        </div>
        <div className={`ledger-entry-amount tone-${entry.tone}`}>{entry.amount}</div>
      </article>
    </div>
  );
}

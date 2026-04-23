import React from "react";
import { PlusIcon } from "./icons";

export function FloatingActionButton({
  ariaLabel,
  onClick,
}: {
  ariaLabel: string;
  onClick?: () => void;
}) {
  return (
    <button
      type="button"
      className="floating-action-button"
      aria-label={ariaLabel}
      onClick={onClick}
    >
      <PlusIcon className="floating-action-button__icon" />
    </button>
  );
}

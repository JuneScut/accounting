import React from "react";

import type { AssetPlaceholder } from "../../lib/types";

export function AssetPlaceholderPanel({
  placeholder,
}: {
  placeholder: AssetPlaceholder;
}) {
  return (
    <section className="asset-placeholder-panel">
      <header className="asset-placeholder-panel__header">
        <div className="asset-placeholder-panel__title">
          <span>{placeholder.title}</span>
        </div>
        <span className="stats-section-card__chevron">›</span>
      </header>
      <p className="asset-placeholder-panel__description">{placeholder.description}</p>
    </section>
  );
}

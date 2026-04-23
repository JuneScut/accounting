import React from "react";

import { AssetPlaceholderPanel } from "../../components/assets/asset-placeholder-panel";
import { MobileAppShell } from "../../components/mobile/app-shell";
import { TopActionBar } from "../../components/mobile/top-action-bar";
import { mobileAssetsData } from "../../lib/mock-data";

export default function AssetsPage() {
  return (
    <MobileAppShell activeTab="assets">
      <TopActionBar title={mobileAssetsData.title} centerLabel="Soon" trailingIcon="user" />
      <div className="page-stack">
        <section className="asset-coming-soon-card">
          <span className="asset-eyebrow">Placeholder</span>
          <h2>{mobileAssetsData.title}</h2>
          <p>{mobileAssetsData.description}</p>
        </section>
        {mobileAssetsData.placeholders.map((placeholder) => (
          <AssetPlaceholderPanel key={placeholder.title} placeholder={placeholder} />
        ))}
      </div>
    </MobileAppShell>
  );
}

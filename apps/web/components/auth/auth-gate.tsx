"use client";

import React from "react";

import { getCurrentUserRequest } from "../../lib/api";
import { clearStoredAuthSession, readStoredAuthSession } from "../../lib/auth";

function isTestRuntime() {
  return process.env.NODE_ENV === "test";
}

export function AuthGate({ children }: { children: React.ReactNode }) {
  const [isReady, setIsReady] = React.useState(isTestRuntime);

  React.useEffect(() => {
    if (isTestRuntime()) {
      return;
    }

    const session = readStoredAuthSession();
    if (!session) {
      redirectToLogin();
      return;
    }

    let cancelled = false;
    getCurrentUserRequest(session.token)
      .then(() => {
        if (!cancelled) {
          setIsReady(true);
        }
      })
      .catch(() => {
        clearStoredAuthSession();
        if (!cancelled) {
          redirectToLogin();
        }
      });

    return () => {
      cancelled = true;
    };
  }, []);

  if (!isReady) {
    return (
      <div className="auth-checking-state" role="status">
        正在确认登录状态
      </div>
    );
  }

  return <>{children}</>;
}

function redirectToLogin() {
  const next = `${window.location.pathname}${window.location.search}`;
  window.location.replace(`/login?next=${encodeURIComponent(next)}`);
}

"use client";

import Link from "next/link";
import React from "react";

import { loginRequest, registerRequest } from "../../lib/api";
import { storeAuthSession } from "../../lib/auth";

type AuthMode = "login" | "register";

const modeCopy = {
  login: {
    eyebrow: "Welcome back",
    title: "登录账本",
    subtitle: "用邮箱和密码进入你的日常账本。",
    submit: "登录",
    switchText: "还没有账号？",
    switchHref: "/register",
    switchLabel: "去注册",
    error: "登录失败，请检查邮箱和密码",
  },
  register: {
    eyebrow: "Create account",
    title: "注册账本",
    subtitle: "创建账号后即可开始记录和导入账单。",
    submit: "注册并登录",
    switchText: "已经有账号？",
    switchHref: "/login",
    switchLabel: "去登录",
    error: "注册失败，请确认邮箱格式和密码长度",
  },
} satisfies Record<AuthMode, Record<string, string>>;

export function AuthPageClient({
  mode,
  nextHref,
}: {
  mode: AuthMode;
  nextHref?: string;
}) {
  const [email, setEmail] = React.useState("");
  const [password, setPassword] = React.useState("");
  const [error, setError] = React.useState<string | null>(null);
  const [isSubmitting, setIsSubmitting] = React.useState(false);
  const copy = modeCopy[mode];
  const safeNextHref = nextHref && nextHref.startsWith("/") && !nextHref.startsWith("//") ? nextHref : "/";

  const handleSubmit = async (event: React.FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    if (isSubmitting) {
      return;
    }

    setIsSubmitting(true);
    setError(null);
    try {
      const request = mode === "login" ? loginRequest : registerRequest;
      const session = await request({ email, password });
      storeAuthSession(session);
      window.location.assign(safeNextHref);
    } catch (submitError) {
      console.error(submitError);
      setError(copy.error);
    } finally {
      setIsSubmitting(false);
    }
  };

  const switchHref = `${copy.switchHref}${safeNextHref !== "/" ? `?next=${encodeURIComponent(safeNextHref)}` : ""}`;

  return (
    <main className="auth-page">
      <section className="auth-panel" aria-labelledby="auth-title">
        <div className="auth-brand-row">
          <div className="auth-brand-mark">¥</div>
          <span>日常账本</span>
        </div>
        <p className="asset-eyebrow">{copy.eyebrow}</p>
        <h1 id="auth-title">{copy.title}</h1>
        <p className="auth-subtitle">{copy.subtitle}</p>

        <form className="auth-form" onSubmit={handleSubmit}>
          <label>
            邮箱
            <input
              type="email"
              autoComplete="email"
              inputMode="email"
              required
              value={email}
              onChange={(event) => setEmail(event.target.value)}
              placeholder="name@example.com"
            />
          </label>
          <label>
            密码
            <input
              type="password"
              autoComplete={mode === "login" ? "current-password" : "new-password"}
              required
              minLength={8}
              value={password}
              onChange={(event) => setPassword(event.target.value)}
              placeholder="至少 8 位"
            />
          </label>
          {error ? <p className="auth-error">{error}</p> : null}
          <button type="submit" className="auth-submit-button" disabled={isSubmitting}>
            {isSubmitting ? "处理中..." : copy.submit}
          </button>
        </form>

        <div className="auth-switch-row">
          <span>{copy.switchText}</span>
          <Link href={switchHref}>{copy.switchLabel}</Link>
        </div>
      </section>
    </main>
  );
}

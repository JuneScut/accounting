import React from "react";
import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, vi } from "vitest";

import LoginPage from "../app/login/page";
import RegisterPage from "../app/register/page";

function jsonResponse(body: unknown, status = 200) {
  return new Response(JSON.stringify(body), {
    status,
    headers: { "Content-Type": "application/json" },
  });
}

let fetchMock: ReturnType<typeof vi.fn>;
let assignMock: ReturnType<typeof vi.fn>;

beforeEach(() => {
  fetchMock = vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
    const url = typeof input === "string" ? input : input.toString();
    const method = init?.method ?? "GET";

    if (url.includes("/api/auth/login") && method === "POST") {
      return jsonResponse({
        token: "login-token",
        expiresAt: "2099-01-01T00:00:00Z",
        user: { id: 1, email: "elena@example.com", createdAt: "2026-05-11T00:00:00Z" },
      });
    }

    if (url.includes("/api/auth/register") && method === "POST") {
      return jsonResponse(
        {
          token: "register-token",
          expiresAt: "2099-01-01T00:00:00Z",
          user: { id: 2, email: "new@example.com", createdAt: "2026-05-11T00:00:00Z" },
        },
        201,
      );
    }

    throw new Error(`Unexpected fetch: ${method} ${url}`);
  });
  vi.stubGlobal("fetch", fetchMock);
  window.localStorage.clear();
  assignMock = vi.fn();
  Object.defineProperty(window, "location", {
    value: { ...window.location, assign: assignMock },
    writable: true,
  });
});

afterEach(() => {
  window.localStorage.clear();
  vi.unstubAllGlobals();
});

describe("Auth pages", () => {
  it("logs in with email and password and stores the auth session", async () => {
    const user = userEvent.setup();

    render(await LoginPage({ searchParams: Promise.resolve({ next: "/stats" }) }));

    await user.type(screen.getByLabelText("邮箱"), "elena@example.com");
    await user.type(screen.getByLabelText("密码"), "password123");
    await user.click(screen.getByRole("button", { name: "登录" }));

    await waitFor(() => expect(assignMock).toHaveBeenCalledWith("/stats"));
    expect(fetchMock).toHaveBeenCalledWith(
      "http://127.0.0.1:8080/api/auth/login",
      expect.objectContaining({
        method: "POST",
        body: JSON.stringify({ email: "elena@example.com", password: "password123" }),
      }),
    );
    expect(window.localStorage.getItem("accounting.auth.session")).toContain("login-token");
  });

  it("registers and keeps the mobile auth styling content", async () => {
    const user = userEvent.setup();

    render(await RegisterPage({ searchParams: Promise.resolve({}) }));

    expect(screen.getByText("日常账本")).toBeInTheDocument();
    expect(screen.getByRole("heading", { name: "注册账本" })).toBeInTheDocument();

    await user.type(screen.getByLabelText("邮箱"), "new@example.com");
    await user.type(screen.getByLabelText("密码"), "password123");
    await user.click(screen.getByRole("button", { name: "注册并登录" }));

    await waitFor(() => expect(assignMock).toHaveBeenCalledWith("/"));
    expect(fetchMock).toHaveBeenCalledWith(
      "http://127.0.0.1:8080/api/auth/register",
      expect.objectContaining({
        method: "POST",
        body: JSON.stringify({ email: "new@example.com", password: "password123" }),
      }),
    );
    expect(window.localStorage.getItem("accounting.auth.session")).toContain("register-token");
  });
});

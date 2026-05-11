import React from "react";

import { AuthPageClient } from "../../components/auth/auth-page-client";

export default async function LoginPage({
  searchParams,
}: {
  searchParams?: Promise<{ next?: string | string[] }>;
}) {
  const resolvedSearchParams = searchParams ? await searchParams : undefined;
  const nextHref = Array.isArray(resolvedSearchParams?.next)
    ? resolvedSearchParams?.next[0]
    : resolvedSearchParams?.next;

  return <AuthPageClient mode="login" nextHref={nextHref} />;
}

"use client";

import { useEffect } from "react";
import { useRouter } from "next/navigation";
import { ROUTES } from "@/constants/routes";
import { useAuth } from "@/features/auth/providers/auth-provider";

export function useRequireAdmin(redirectTo = ROUTES.tasks) {
  const { isAdmin, loading } = useAuth();
  const router = useRouter();

  useEffect(() => {
    if (!loading && !isAdmin) router.replace(redirectTo);
  }, [isAdmin, loading, router, redirectTo]);

  return { isAdmin, loading };
}

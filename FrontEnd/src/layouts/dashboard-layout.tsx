"use client";

import { useEffect } from "react";
import { useRouter } from "next/navigation";
import { ROUTES } from "@/constants/routes";
import { useAuth } from "@/features/auth";
import { AppSidebar } from "@/layouts/app-sidebar";
import { Skeleton } from "@/components/ui/skeleton";

export function DashboardLayout({ children }: { children: React.ReactNode }) {
  const { user, loading } = useAuth();
  const router = useRouter();

  useEffect(() => {
    if (!loading && !user) router.replace(ROUTES.login);
  }, [loading, user, router]);

  if (loading) {
    return (
      <div className="flex min-h-screen items-center justify-center bg-background p-8">
        <div className="w-full max-w-md space-y-4">
          <Skeleton className="h-8 w-48" />
          <Skeleton className="h-4 w-full" />
          <Skeleton className="h-4 w-3/4" />
        </div>
      </div>
    );
  }

  if (!user) return null;

  return (
    <div className="flex h-dvh min-h-screen overflow-hidden" dir="ltr">
      <AppSidebar />
      <main className="min-h-0 flex-1 overflow-y-auto bg-background">
        <div className="mx-auto w-full max-w-11/12 p-6 md:p-8">{children}</div>
      </main>
    </div>
  );
}

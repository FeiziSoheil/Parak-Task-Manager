"use client";

import { Toaster } from "sonner";
import { AuthProvider } from "@/features/auth";
import { ThemeProvider, useTheme } from "@/providers/theme-provider";

function ThemedToaster() {
  const { resolvedTheme } = useTheme();
  return (
    <Toaster
      position="top-center"
      richColors
      dir="ltr"
      theme={resolvedTheme}
    />
  );
}

export function AppProviders({ children }: { children: React.ReactNode }) {
  return (
    <ThemeProvider>
      <AuthProvider>
        {children}
        <ThemedToaster />
      </AuthProvider>
    </ThemeProvider>
  );
}

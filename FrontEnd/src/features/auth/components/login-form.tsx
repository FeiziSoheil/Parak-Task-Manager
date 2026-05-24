"use client";

import { useEffect, useMemo, useState } from "react";
import { useRouter } from "next/navigation";
import { toast } from "sonner";
import { MapPin } from "lucide-react";
import { ROUTES } from "@/constants/routes";
import { useAuth } from "@/features/auth/providers/auth-provider";
import { ApiClientError } from "@/services/api";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { ThemeToggle } from "@/components/theme/theme-toggle";
import Plasma from "@/components/ui/Plasma";
import { useTheme } from "@/providers/theme-provider";
import { cn } from "@/lib/utils";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";

const PLASMA_THEME = {
  light: {
    color: "#3d4f7a",
    opacity: 0.4,
    speed: 0.75,
    scale: 1.15,
    veil: "bg-background/88",
  },
  dark: {
    color: "#e8e8e8",
    opacity: 0.55,
    speed: 1,
    scale: 1,
    veil: "bg-background/72",
  },
} as const;

export function LoginForm() {
  const { login, user, loading } = useAuth();
  const { resolvedTheme } = useTheme();
  const router = useRouter();
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [submitting, setSubmitting] = useState(false);

  const plasma = useMemo(
    () => PLASMA_THEME[resolvedTheme],
    [resolvedTheme]
  );

  useEffect(() => {
    if (!loading && user) {
      router.replace(user.role === "ADMIN" ? ROUTES.dashboard : ROUTES.tasks);
    }
  }, [user, loading, router]);

  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault();
    setSubmitting(true);
    try {
      await login(email, password);
      toast.success("Signed in successfully");
    } catch (err) {
      const msg =
        err instanceof ApiClientError ? err.message : "Sign-in failed";
      toast.error(msg);
    } finally {
      setSubmitting(false);
    }
  }

  return (
    <div className="relative flex min-h-screen items-center justify-center overflow-hidden bg-background p-4">
      <div className="absolute inset-0" aria-hidden>
        <Plasma
          color={plasma.color}
          opacity={plasma.opacity}
          speed={plasma.speed}
          scale={plasma.scale}
          mouseInteractive
        />
      </div>
      <div
        className={cn(
          "pointer-events-none absolute inset-0",
          plasma.veil
        )}
        aria-hidden
      />
      <div className="absolute right-4 top-4 z-20 w-40">
        <ThemeToggle />
      </div>
      <Card className="relative z-10 w-full max-w-md border-border/60 bg-card/90 shadow-xl backdrop-blur-md">
        <CardHeader className="text-center">
          <div className="mx-auto mb-4 flex h-12 w-12 items-center justify-center rounded-xl bg-primary text-primary-foreground">
            <MapPin className="h-6 w-6" />
          </div>
          <CardTitle className="text-xl">Geo Task Manager</CardTitle>
          <CardDescription>Sign in to your account to continue</CardDescription>
        </CardHeader>
        <CardContent>
          <form onSubmit={handleSubmit} className="space-y-4">
            <div className="space-y-2">
              <Label htmlFor="email">Email</Label>
              <Input
                id="email"
                type="email"
                placeholder="admin@example.com"
                value={email}
                onChange={(e) => setEmail(e.target.value)}
                required
                dir="ltr"
                className="text-left"
              />
            </div>
            <div className="space-y-2">
              <Label htmlFor="password">Password</Label>
              <Input
                id="password"
                type="password"
                value={password}
                onChange={(e) => setPassword(e.target.value)}
                required
                dir="ltr"
                className="text-left"
              />
            </div>
            <Button type="submit" className="w-full" disabled={submitting}>
              {submitting ? "Signing in..." : "Sign in"}
            </Button>
          </form>
        </CardContent>
      </Card>
    </div>
  );
}

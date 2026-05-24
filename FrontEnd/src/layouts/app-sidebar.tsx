"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import {
  BarChart3,
  FolderKanban,
  LayoutDashboard,
  ListTodo,
  LogOut,
  MapPin,
  Search,
  Users,
  UserCircle,
} from "lucide-react";
import { cn } from "@/lib/utils";
import { ROUTES } from "@/constants/routes";
import { useAuth } from "@/features/auth";
import { ThemeToggle } from "@/components/theme/theme-toggle";
import { Button } from "@/components/ui/button";
import { Separator } from "@/components/ui/separator";

const navItems = [
  { href: ROUTES.dashboard, label: "Dashboard", icon: LayoutDashboard, adminOnly: true },
  { href: ROUTES.tasks, label: "Tasks", icon: ListTodo },
  { href: ROUTES.projects, label: "Projects", icon: FolderKanban },
  { href: ROUTES.search, label: "Search", icon: Search },
  { href: ROUTES.users, label: "Users", icon: Users, adminOnly: true },
  { href: ROUTES.analytics, label: "Geo analytics", icon: MapPin, adminOnly: true },
  { href: ROUTES.profile, label: "Profile", icon: UserCircle },
];

export function AppSidebar() {
  const pathname = usePathname();
  const { user, isAdmin, logout } = useAuth();

  const items = navItems.filter((item) => !item.adminOnly || isAdmin);

  return (
    <aside className="flex h-dvh min-h-screen w-64 shrink-0 flex-col border-r border-border bg-sidebar text-sidebar-foreground dark:border-border/60">
      <div className="flex items-center gap-2 px-6 py-5">
        <div className="flex h-9 w-9 items-center justify-center rounded-lg bg-accent text-foreground">
          <BarChart3 className="h-5 w-5" />
        </div>
        <div>
          <p className="text-sm font-semibold">Geo Task</p>
          <p className="text-xs text-muted-foreground">Task management</p>
        </div>
      </div>
      <Separator />
      <nav className="flex-1 space-y-1 p-3">
        {items.map((item) => {
          const active =
            pathname === item.href || pathname.startsWith(`${item.href}/`);
          const Icon = item.icon;
          return (
            <Link
              key={item.href}
              href={item.href}
              className={cn(
                "flex items-center gap-3 rounded-lg px-3 py-2.5 text-sm font-medium transition-colors",
                active
                  ? "bg-accent text-foreground"
                  : "text-muted-foreground hover:bg-accent/80 hover:text-foreground"
              )}
            >
              <Icon className="h-4 w-4 shrink-0" />
              {item.label}
            </Link>
          );
        })}
      </nav>
      <div className="border-t border-border p-4">
        <div className="mb-3 px-1">
          <p className="truncate text-sm font-medium">{user?.full_name}</p>
          <p className="truncate text-xs text-muted-foreground">{user?.email}</p>
        </div>
        <div className="mb-2">
          <ThemeToggle />
        </div>
        <Button variant="outline" className="w-full" onClick={logout}>
          <LogOut className="h-4 w-4" />
          Sign out
        </Button>
      </div>
    </aside>
  );
}

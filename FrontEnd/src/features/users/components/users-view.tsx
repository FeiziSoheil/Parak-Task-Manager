"use client";

import { useCallback, useEffect, useState } from "react";
import { Trash2 } from "lucide-react";
import { toast } from "sonner";
import { useAuth, useRequireAdmin } from "@/features/auth";
import { ROLE_LABELS } from "@/constants/labels";
import { api } from "@/services/api";
import type { PaginationMeta, User } from "@/types";
import { PageHeader } from "@/components/common/page-header";
import { EmptyState } from "@/components/common/empty-state";
import { Pagination } from "@/components/common/pagination";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { CreateUserDialog } from "@/features/users/components/create-user-dialog";

export function UsersView() {
  const { token } = useAuth();
  const { loading: authLoading } = useRequireAdmin();
  const [users, setUsers] = useState<User[]>([]);
  const [meta, setMeta] = useState<PaginationMeta>();
  const [page, setPage] = useState(1);
  const [loading, setLoading] = useState(true);
  const load = useCallback(async () => {
    if (!token) return;
    setLoading(true);
    try {
      const res = await api.listUsers(token, { page, limit: 20 });
      setUsers(res.data);
      setMeta(res.meta);
    } catch {
      toast.error("Failed to load users");
    } finally {
      setLoading(false);
    }
  }, [token, page]);

  useEffect(() => {
    if (!authLoading) load();
  }, [authLoading, load]);

  async function handleDelete(id: string) {
    if (!token || !confirm("Delete this user?")) return;
    try {
      await api.deleteUser(token, id);
      toast.success("User deleted");
      load();
    } catch {
      toast.error("Delete failed");
    }
  }

  return (
    <div>
      <PageHeader
        title="Users"
        description="Manage system users"
        action={
          token ? <CreateUserDialog token={token} onCreated={load} /> : null
        }
      />

      {loading ? (
        <p className="text-sm text-muted-foreground">Loading...</p>
      ) : users.length === 0 ? (
        <EmptyState message="No users found" />
      ) : (
        <div className="overflow-hidden rounded-xl border border-border">
          <table className="data-table">
            <thead>
              <tr>
                <th>Name</th>
                <th>Email</th>
                <th>Role</th>
                <th>Location</th>
                <th />
              </tr>
            </thead>
            <tbody>
              {users.map((u) => (
                <tr key={u.id}>
                  <td>{u.full_name}</td>
                  <td className="font-mono text-xs" dir="ltr">
                    {u.email}
                  </td>
                  <td>
                    <Badge variant={u.role === "ADMIN" ? "default" : "secondary"}>
                      {ROLE_LABELS[u.role]}
                    </Badge>
                  </td>
                  <td className="text-muted-foreground">
                    {u.city ? `${u.city}, ${u.province}` : u.province}
                  </td>
                  <td>
                    <Button
                      variant="ghost"
                      size="icon"
                      onClick={() => handleDelete(u.id)}
                    >
                      <Trash2 className="h-4 w-4 text-destructive" />
                    </Button>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
      <Pagination meta={meta} onPageChange={setPage} />
    </div>
  );
}

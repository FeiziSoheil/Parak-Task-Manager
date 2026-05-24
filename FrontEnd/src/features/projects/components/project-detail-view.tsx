"use client";

import { useCallback, useEffect, useState } from "react";
import { useParams, useRouter } from "next/navigation";
import Link from "next/link";
import { ArrowLeft, Trash2, UserPlus } from "lucide-react";
import { toast } from "sonner";
import { useAuth } from "@/features/auth";
import { api } from "@/services/api";
import type { Project, User } from "@/types";
import { PageHeader } from "@/components/common/page-header";
import { Button } from "@/components/ui/button";
import { Card, CardContent } from "@/components/ui/card";
import { Label } from "@/components/ui/label";
import { NativeSelect } from "@/components/ui/native-select";
import { Skeleton } from "@/components/ui/skeleton";
import { formatDate } from "@/lib/utils";

export function ProjectDetailView() {
  const { id } = useParams<{ id: string }>();
  const { token, isAdmin } = useAuth();
  const router = useRouter();
  const [project, setProject] = useState<Project | null>(null);
  const [users, setUsers] = useState<User[]>([]);
  const [memberId, setMemberId] = useState("");
  const [loading, setLoading] = useState(true);

  const load = useCallback(async () => {
    if (!token || !id) return;
    try {
      const { data } = await api.getProject(token, id);
      setProject(data);
    } catch {
      toast.error("Project not found");
      router.push("/projects");
    } finally {
      setLoading(false);
    }
  }, [token, id, router]);

  useEffect(() => {
    load();
  }, [load]);

  useEffect(() => {
    if (!token || !isAdmin) return;
    api.listUsers(token, { limit: 100 }).then((r) => setUsers(r.data));
  }, [token, isAdmin]);

  async function addMember() {
    if (!token || !id || !memberId) return;
    try {
      await api.addMember(token, id, memberId);
      toast.success("Member added");
      setMemberId("");
      load();
    } catch {
      toast.error("Failed to add member");
    }
  }

  async function removeMember(userId: string) {
    if (!token || !id) return;
    try {
      await api.removeMember(token, id, userId);
      toast.success("Member removed");
      load();
    } catch {
      toast.error("Failed to remove member");
    }
  }

  async function handleDelete() {
    if (!token || !id || !confirm("Delete this project?")) return;
    try {
      await api.deleteProject(token, id);
      toast.success("Project deleted");
      router.push("/projects");
    } catch {
      toast.error("Delete failed");
    }
  }

  if (loading) return <Skeleton className="h-48 w-full rounded-xl" />;
  if (!project) return null;

  return (
    <div>
      <Link
        href="/projects"
        className="mb-4 inline-flex items-center gap-1 text-sm text-muted-foreground hover:text-foreground"
      >
        <ArrowLeft className="h-4 w-4" />
        Back
      </Link>
      <PageHeader
        title={project.title}
        action={
          isAdmin ? (
            <Button variant="destructive" size="sm" onClick={handleDelete}>
              <Trash2 className="h-4 w-4" />
              Delete project
            </Button>
          ) : undefined
        }
      />
      <Card className="mb-6">
        <CardContent className="pt-6">
          <p className="text-sm text-muted-foreground">
            {project.description || "No description"}
          </p>
          <p className="mt-4 text-xs text-muted-foreground">
            Created: {formatDate(project.created_at)}
          </p>
        </CardContent>
      </Card>

      <h2 className="mb-4 text-lg font-semibold">Members ({project.members.length})</h2>
      <ul className="mb-6 space-y-2">
        {project.members.map((member) => (
          <li
            key={member.id}
            className="flex items-center justify-between rounded-lg border border-border bg-card px-4 py-2 text-sm"
          >
            <div>
              <p className="font-medium">{member.full_name || member.id}</p>
              {member.email ? (
                <p className="text-muted-foreground">{member.email}</p>
              ) : null}
            </div>
            {isAdmin && (
              <Button
                variant="ghost"
                size="sm"
                onClick={() => removeMember(member.id)}
              >
                Remove
              </Button>
            )}
          </li>
        ))}
      </ul>

      {isAdmin && (
        <Card>
          <CardContent className="flex flex-wrap items-end gap-3 pt-6">
            <div className="min-w-[200px] flex-1 space-y-2">
              <Label>Add member</Label>
              <NativeSelect
                value={memberId}
                onChange={(e) => setMemberId(e.target.value)}
              >
                <option value="">Select user</option>
                {users
                  .filter(
                    (u) => !project.members.some((m) => m.id === u.id),
                  )
                  .map((u) => (
                    <option key={u.id} value={u.id}>
                      {u.full_name}
                    </option>
                  ))}
              </NativeSelect>
            </div>
            <Button onClick={addMember} disabled={!memberId}>
              <UserPlus className="h-4 w-4" />
              Add
            </Button>
          </CardContent>
        </Card>
      )}
    </div>
  );
}

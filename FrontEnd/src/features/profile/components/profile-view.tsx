"use client";

import { useState } from "react";
import { toast } from "sonner";
import { useAuth } from "@/features/auth";
import { api } from "@/services/api";
import { ROLE_LABELS } from "@/constants/labels";
import { PageHeader } from "@/components/common/page-header";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Badge } from "@/components/ui/badge";

export function ProfileView() {
  const { user, token, refreshUser } = useAuth();
  const [saving, setSaving] = useState(false);

  async function handleSubmit(e: React.FormEvent<HTMLFormElement>) {
    e.preventDefault();
    if (!token) return;
    const fd = new FormData(e.currentTarget);
    const body: Record<string, unknown> = {
      full_name: fd.get("full_name"),
      province: fd.get("province"),
      city: fd.get("city"),
    };
    const lon = fd.get("longitude");
    const lat = fd.get("latitude");
    if (lon && lat) {
      body.longitude = parseFloat(String(lon));
      body.latitude = parseFloat(String(lat));
    }
    const pwd = fd.get("password");
    if (pwd && String(pwd).length >= 8) body.password = pwd;

    setSaving(true);
    try {
      await api.updateMe(token, body);
      await refreshUser();
      toast.success("Profile updated");
    } catch {
      toast.error("Update failed");
    } finally {
      setSaving(false);
    }
  }

  if (!user) return null;

  const [lon, lat] = user.location?.coordinates ?? [0, 0];

  return (
    <div>
      <PageHeader title="Profile" description="Edit your account details" />

      <Card className="max-w-xl">
        <CardHeader>
          <CardTitle className="text-base flex items-center gap-2">
            {user.full_name}
            <Badge>{ROLE_LABELS[user.role]}</Badge>
          </CardTitle>
          <p className="text-sm text-muted-foreground" dir="ltr">
            {user.email}
          </p>
        </CardHeader>
        <CardContent>
          <form onSubmit={handleSubmit} className="space-y-4">
            <div className="space-y-2">
              <Label>Name</Label>
              <Input name="full_name" defaultValue={user.full_name} required />
            </div>
            <div className="grid gap-4 sm:grid-cols-2">
              <div className="space-y-2">
                <Label>Province</Label>
                <Input name="province" defaultValue={user.province} required />
              </div>
              <div className="space-y-2">
                <Label>City</Label>
                <Input name="city" defaultValue={user.city} required />
              </div>
            </div>
            <div className="grid gap-4 sm:grid-cols-2">
              <div className="space-y-2">
                <Label>Longitude</Label>
                <Input
                  name="longitude"
                  type="number"
                  step="any"
                  defaultValue={lon}
                  dir="ltr"
                />
              </div>
              <div className="space-y-2">
                <Label>Latitude</Label>
                <Input
                  name="latitude"
                  type="number"
                  step="any"
                  defaultValue={lat}
                  dir="ltr"
                />
              </div>
            </div>
            <div className="space-y-2">
              <Label>New password (optional)</Label>
              <Input
                name="password"
                type="password"
                minLength={8}
                placeholder="At least 8 characters"
                dir="ltr"
              />
            </div>
            <Button type="submit" disabled={saving}>
              {saving ? "Saving..." : "Save changes"}
            </Button>
          </form>
        </CardContent>
      </Card>
    </div>
  );
}

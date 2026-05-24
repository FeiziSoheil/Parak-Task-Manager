"use client";

import { useState } from "react";
import { Plus } from "lucide-react";
import { toast } from "sonner";
import { DEFAULT_LOCATION } from "@/constants/location";
import { ROLE_LABELS } from "@/constants/labels";
import { api } from "@/services/api";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { NativeSelect } from "@/components/ui/native-select";
import { Label } from "@/components/ui/label";
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from "@/components/ui/dialog";
import { LocationPicker } from "@/features/users/components/location-picker/location-picker";
import type { UserLocationValue } from "@/features/users/types/location";

type CreateUserDialogProps = {
  token: string;
  onCreated: () => void;
};

export function CreateUserDialog({ token, onCreated }: CreateUserDialogProps) {
  const [open, setOpen] = useState(false);
  const [submitting, setSubmitting] = useState(false);
  const [location, setLocation] = useState<UserLocationValue>({
    ...DEFAULT_LOCATION,
  });

  function handleOpenChange(next: boolean) {
    setOpen(next);
    if (!next) {
      setLocation({ ...DEFAULT_LOCATION });
    }
  }

  async function handleSubmit(e: React.FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const fd = new FormData(e.currentTarget);

    if (!location.province.trim()) {
      toast.error("Province is required");
      return;
    }
    if (!location.city.trim()) {
      toast.error("City is required");
      return;
    }

    setSubmitting(true);
    try {
      await api.createUser(token, {
        full_name: fd.get("full_name"),
        email: fd.get("email"),
        password: fd.get("password"),
        role: fd.get("role"),
        province: location.province.trim(),
        city: location.city.trim(),
        longitude: location.longitude,
        latitude: location.latitude,
      });
      toast.success("User created");
      handleOpenChange(false);
      onCreated();
    } catch {
      toast.error("Failed to create user");
    } finally {
      setSubmitting(false);
    }
  }

  return (
    <Dialog open={open} onOpenChange={handleOpenChange}>
      <DialogTrigger asChild>
        <Button>
          <Plus className="h-4 w-4" />
          New user
        </Button>
      </DialogTrigger>
      <DialogContent className="max-h-[92vh] max-w-3xl overflow-y-auto sm:max-w-4xl">
        <DialogHeader>
          <DialogTitle>Create user</DialogTitle>
        </DialogHeader>
        <form onSubmit={handleSubmit} className="space-y-6">
          <div className="grid gap-3 sm:grid-cols-2">
            <div className="space-y-2 sm:col-span-2">
              <Label htmlFor="full_name">Name</Label>
              <Input id="full_name" name="full_name" required />
            </div>
            <div className="space-y-2">
              <Label htmlFor="email">Email</Label>
              <Input
                id="email"
                name="email"
                type="email"
                required
                dir="ltr"
                className="text-left"
              />
            </div>
            <div className="space-y-2">
              <Label htmlFor="password">Password (min. 8)</Label>
              <Input
                id="password"
                name="password"
                type="password"
                required
                minLength={8}
                dir="ltr"
                className="text-left"
              />
            </div>
            <div className="space-y-2 sm:col-span-2">
              <Label htmlFor="role">Role</Label>
              <NativeSelect id="role" name="role" required defaultValue="USER">
                <option value="USER">{ROLE_LABELS.USER}</option>
                <option value="ADMIN">{ROLE_LABELS.ADMIN}</option>
              </NativeSelect>
            </div>
          </div>

          <LocationPicker value={location} onChange={setLocation} />

          <Button type="submit" className="w-full" disabled={submitting}>
            {submitting ? "Saving..." : "Save user"}
          </Button>
        </form>
      </DialogContent>
    </Dialog>
  );
}

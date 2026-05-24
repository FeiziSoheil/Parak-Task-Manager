import { Badge } from "@/components/ui/badge";
import { STATUS_LABELS } from "@/constants/labels";
import type { TaskStatus } from "@/types";

const variants: Record<TaskStatus, "secondary" | "warning" | "success"> = {
  TODO: "secondary",
  IN_PROGRESS: "warning",
  DONE: "success",
};

export function TaskStatusBadge({ status }: { status: TaskStatus }) {
  return <Badge variant={variants[status]}>{STATUS_LABELS[status]}</Badge>;
}

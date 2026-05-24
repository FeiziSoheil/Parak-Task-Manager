import { Badge } from "@/components/ui/badge";
import { PRIORITY_LABELS } from "@/constants/labels";
import type { TaskPriority } from "@/types";

export function TaskPriorityBadge({ priority }: { priority: TaskPriority }) {
  const variant =
    priority === "HIGH" ? "danger" : priority === "MEDIUM" ? "warning" : "secondary";
  return <Badge variant={variant}>{PRIORITY_LABELS[priority]}</Badge>;
}

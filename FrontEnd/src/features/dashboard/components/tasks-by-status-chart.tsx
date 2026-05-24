"use client";

import { useMemo } from "react";
import {
  Cell,
  Pie,
  PieChart,
  ResponsiveContainer,
  Tooltip,
} from "recharts";
import type { PieLabelRenderProps } from "recharts";
import { STATUS_LABELS } from "@/constants/labels";
import type { TaskStatus } from "@/types";

const RADIAN = Math.PI / 180;

/** Clockwise from top — matches reference donut layout */
const STATUS_ORDER: TaskStatus[] = ["TODO", "DONE", "IN_PROGRESS"];

const STATUS_COLORS: Record<TaskStatus, string> = {
  TODO: "#F2B872",
  IN_PROGRESS: "#4F83F1",
  DONE: "#B191F4",
};

const CHART_DISPLAY_LABELS: Record<TaskStatus, string> = {
  TODO: "Task",
  IN_PROGRESS: "in progress",
  DONE: "Done",
};

const MIN_LABEL_PERCENT = 0.08;

type ChartRow = {
  status: TaskStatus;
  label: string;
  displayLabel: string;
  count: number;
};

type TooltipPayload = {
  payload?: ChartRow;
  percent?: number;
};

type SliceGeometry = {
  cx: number;
  cy: number;
  midAngle: number;
  outerRadius: number;
  percent: number;
};

function sliceGeometry(props: PieLabelRenderProps): SliceGeometry | null {
  const { cx, cy, midAngle, outerRadius, percent } = props;
  if (
    cx == null ||
    cy == null ||
    midAngle == null ||
    outerRadius == null ||
    percent == null ||
    percent < MIN_LABEL_PERCENT
  ) {
    return null;
  }
  return { cx, cy, midAngle, outerRadius, percent };
}

function elbowPoints({ cx, cy, midAngle, outerRadius }: SliceGeometry) {
  const sin = Math.sin(-RADIAN * midAngle);
  const cos = Math.cos(-RADIAN * midAngle);
  const sx = cx + (outerRadius + 2) * cos;
  const sy = cy + (outerRadius + 2) * sin;
  const mx = cx + (outerRadius + 22) * cos;
  const my = cy + (outerRadius + 22) * sin;
  const isRight = cos >= 0;
  const ex = mx + (isRight ? 1 : -1) * 32;
  const ey = my;
  return { sx, sy, mx, my, ex, ey, isRight };
}

function SliceLabelLine(props: PieLabelRenderProps) {
  const geometry = sliceGeometry(props);
  if (!geometry) return <g />;

  const { sx, sy, mx, my, ex, ey, isRight } = elbowPoints(geometry);
  const dotX = ex + (isRight ? -6 : 6);

  return (
    <g className="pointer-events-none">
      <polyline
        points={`${sx},${sy} ${mx},${my} ${ex},${ey}`}
        stroke="currentColor"
        strokeWidth={1}
        fill="none"
      />
      <circle cx={dotX} cy={ey} r={3} fill="currentColor" />
    </g>
  );
}

function SliceLabel(props: PieLabelRenderProps) {
  const geometry = sliceGeometry(props);
  if (!geometry) return null;

  const row = props.payload as ChartRow | undefined;
  const { ex, ey, isRight } = elbowPoints(geometry);
  const textAnchor = isRight ? "start" : "end";
  const textX = ex + (isRight ? 10 : -10);
  const percentText = `${Math.round(geometry.percent * 100)}%`;

  return (
    <g className="pointer-events-none fill-foreground">
      <text
        x={textX}
        y={ey - 5}
        textAnchor={textAnchor}
        className="text-[13px] font-normal"
      >
        {row?.displayLabel ?? row?.label}
      </text>
      <text
        x={textX}
        y={ey + 12}
        textAnchor={textAnchor}
        className="text-[13px] font-normal"
      >
        {percentText}
      </text>
    </g>
  );
}

function ChartTooltip({
  active,
  payload,
}: {
  active?: boolean;
  payload?: TooltipPayload[];
}) {
  if (!active || !payload?.length) return null;
  const row = payload[0].payload;
  const percent = payload[0].percent;
  if (!row) return null;
  return (
    <div className="surface-overlay px-3 py-2 text-sm">
      <p className="font-medium">{row.label}</p>
      <p className="text-muted-foreground">
        {row.count} {row.count === 1 ? "task" : "tasks"}
        {percent != null && ` · ${(percent * 100).toFixed(0)}%`}
      </p>
    </div>
  );
}

export function TasksByStatusChart({
  tasksByStatus,
}: {
  tasksByStatus: Record<string, number>;
}) {
  const data = useMemo<ChartRow[]>(
    () =>
      STATUS_ORDER.map((status) => ({
        status,
        label: STATUS_LABELS[status],
        displayLabel: CHART_DISPLAY_LABELS[status],
        count: tasksByStatus[status] ?? 0,
      })).filter((row) => row.count > 0),
    [tasksByStatus]
  );

  const total = useMemo(
    () =>
      STATUS_ORDER.reduce((sum, status) => sum + (tasksByStatus[status] ?? 0), 0),
    [tasksByStatus]
  );

  if (total === 0) {
    return (
      <p className="py-12 text-center text-sm text-muted-foreground">
        No tasks to display
      </p>
    );
  }

  return (
    <div className="h-80 w-full text-foreground">
      <ResponsiveContainer width="100%" height="100%">
        <PieChart margin={{ top: 28, right: 88, bottom: 28, left: 88 }}>
          <Pie
            data={data}
            dataKey="count"
            nameKey="label"
            cx="50%"
            cy="50%"
            startAngle={90}
            endAngle={-270}
            innerRadius="52%"
            outerRadius="78%"
            paddingAngle={0}
            strokeWidth={0}
            label={SliceLabel}
            labelLine={SliceLabelLine}
          >
            {data.map((row) => (
              <Cell key={row.status} fill={STATUS_COLORS[row.status]} />
            ))}
          </Pie>
          <Tooltip content={<ChartTooltip />} />
        </PieChart>
      </ResponsiveContainer>
    </div>
  );
}

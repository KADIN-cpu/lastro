import { clsx } from "clsx";
import type { ReactNode } from "react";
import type { MovementType, OrderStatus } from "@/types";
import { movementLabel, orderStatusLabel } from "@/lib/labels";

type Tone = "outline" | "ink" | "signal" | "muted";

const tones: Record<Tone, string> = {
  outline: "border-ink text-ink",
  ink: "border-ink bg-ink text-paper",
  signal: "border-ink bg-signal text-ink",
  muted: "border-muted/50 text-muted",
};

export function Tag({ tone = "outline", children, className }: { tone?: Tone; children: ReactNode; className?: string }) {
  return (
    <span
      className={clsx(
        "inline-flex h-[22px] items-center whitespace-nowrap border px-1.5 font-mono text-[10.5px] font-medium uppercase tracking-[0.08em]",
        tones[tone],
        className,
      )}
    >
      {children}
    </span>
  );
}

const statusTone: Record<OrderStatus, Tone> = {
  draft: "outline",
  submitted: "signal",
  approved: "ink",
  received: "muted",
  cancelled: "muted",
};

export function OrderStatusTag({ status }: { status: OrderStatus }) {
  return (
    <Tag tone={statusTone[status]} className={status === "cancelled" ? "line-through" : undefined}>
      {orderStatusLabel[status]}
    </Tag>
  );
}

export function MovementTag({ type }: { type: MovementType }) {
  const marker = type === "in" ? "+" : type === "out" ? "−" : "±";
  return (
    <Tag tone={type === "out" ? "outline" : type === "in" ? "ink" : "muted"}>
      {marker} {movementLabel[type]}
    </Tag>
  );
}

/** Coloured delta like "+120" / "−4", used in movement tables. */
export function Delta({ value }: { value: number }) {
  if (value === 0) return <span className="font-mono text-muted">0</span>;
  return (
    <span className="font-mono font-medium">
      {value > 0 ? `+${value}` : `−${Math.abs(value)}`}
    </span>
  );
}

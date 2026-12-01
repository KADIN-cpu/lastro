import { clsx } from "clsx";
import type { ButtonHTMLAttributes } from "react";

type Variant = "primary" | "signal" | "ghost" | "danger";
type Size = "sm" | "md";

const variants: Record<Variant, string> = {
  primary: "bg-ink text-paper border-ink shadow-[var(--shadow-hard-signal)] hover:bg-paper hover:text-ink",
  signal: "bg-signal text-ink border-ink shadow-[var(--shadow-hard)] hover:bg-ink hover:text-paper",
  ghost: "bg-transparent text-ink border-ink hover:bg-ink hover:text-paper",
  danger: "bg-transparent text-signal-ink border-signal-ink hover:bg-signal-ink hover:text-paper",
};

const sizes: Record<Size, string> = {
  sm: "h-8 px-3 text-[12px]",
  md: "h-10 px-4 text-[13px]",
};

export interface ButtonProps extends ButtonHTMLAttributes<HTMLButtonElement> {
  variant?: Variant;
  size?: Size;
  loading?: boolean;
}

export function Button({
  variant = "primary",
  size = "md",
  loading = false,
  disabled,
  className,
  children,
  type = "button",
  ...rest
}: ButtonProps) {
  return (
    <button
      type={type}
      disabled={disabled || loading}
      aria-busy={loading || undefined}
      className={clsx(
        "inline-flex items-center justify-center gap-2 border-2 font-mono font-medium uppercase tracking-[0.08em]",
        "transition-[background-color,color,transform,box-shadow] duration-100 ease-[var(--ease-snap)]",
        "active:translate-x-[3px] active:translate-y-[3px] active:shadow-none",
        "disabled:pointer-events-none disabled:opacity-45",
        variants[variant],
        sizes[size],
        className,
      )}
      {...rest}
    >
      {loading ? <span className="animate-pulse">Processando</span> : children}
    </button>
  );
}

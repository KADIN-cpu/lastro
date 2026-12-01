import { clsx } from "clsx";
import type { HTMLAttributes, ReactNode, TdHTMLAttributes, ThHTMLAttributes } from "react";

export function Table({ children, className }: { children: ReactNode; className?: string }) {
  return (
    <div className={clsx("overflow-x-auto border-y border-ink", className)}>
      <table className="w-full border-collapse text-left text-[14px]">{children}</table>
    </div>
  );
}

export function Th({ className, align, ...rest }: ThHTMLAttributes<HTMLTableCellElement> & { align?: "right" }) {
  return (
    <th
      scope="col"
      className={clsx(
        "label h-9 whitespace-nowrap border-b border-ink bg-paper-2 px-3 font-normal",
        align === "right" && "text-right",
        className,
      )}
      {...rest}
    />
  );
}

export function Td({ className, align, mono, ...rest }: TdHTMLAttributes<HTMLTableCellElement> & { align?: "right"; mono?: boolean }) {
  return (
    <td
      className={clsx(
        "h-11 border-b border-ink/15 px-3 align-middle",
        align === "right" && "text-right",
        mono && "font-mono text-[13px]",
        className,
      )}
      {...rest}
    />
  );
}

export function Tr({ className, interactive, ...rest }: HTMLAttributes<HTMLTableRowElement> & { interactive?: boolean }) {
  return (
    <tr
      className={clsx(
        interactive && "cursor-pointer transition-colors duration-75 hover:bg-paper-2 focus-within:bg-paper-2",
        className,
      )}
      {...rest}
    />
  );
}

/** Placeholder rows that keep the table height stable while loading. */
export function SkeletonRows({ cols, rows = 6 }: { cols: number; rows?: number }) {
  return (
    <>
      {Array.from({ length: rows }, (_, r) => (
        <tr key={r} aria-hidden>
          {Array.from({ length: cols }, (_, c) => (
            <td key={c} className="h-11 border-b border-ink/15 px-3">
              <span className="block h-2.5 animate-pulse bg-paper-3" style={{ width: `${40 + ((r * 7 + c * 13) % 45)}%` }} />
            </td>
          ))}
        </tr>
      ))}
    </>
  );
}

export function EmptyRow({ cols, title, children }: { cols: number; title: string; children?: ReactNode }) {
  return (
    <tr>
      <td colSpan={cols} className="px-3 py-14">
        <div className="mx-auto max-w-sm text-center">
          <p className="label mb-2">Sem resultados</p>
          <p className="text-[15px] font-semibold">{title}</p>
          {children ? <div className="mt-2 text-[13px] text-muted">{children}</div> : null}
        </div>
      </td>
    </tr>
  );
}

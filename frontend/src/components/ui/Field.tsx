import { clsx } from "clsx";
import {
  forwardRef,
  useId,
  type InputHTMLAttributes,
  type ReactNode,
  type SelectHTMLAttributes,
  type TextareaHTMLAttributes,
} from "react";

const control =
  "w-full border border-ink bg-paper px-3 text-[14px] text-ink placeholder:text-muted/70 " +
  "focus:outline-none focus:border-signal focus:shadow-[inset_0_0_0_1px_var(--color-signal)] " +
  "aria-[invalid=true]:border-signal-ink aria-[invalid=true]:bg-signal/5 disabled:bg-paper-2 disabled:text-muted";

interface FieldShellProps {
  label: string;
  error?: string;
  hint?: string;
  className?: string;
  children: (props: { id: string; "aria-invalid": boolean; "aria-describedby"?: string }) => ReactNode;
}

function FieldShell({ label, error, hint, className, children }: FieldShellProps) {
  const id = useId();
  const describedBy = error ? `${id}-error` : hint ? `${id}-hint` : undefined;
  return (
    <div className={clsx("flex flex-col gap-1.5", className)}>
      <label htmlFor={id} className="label text-ink">
        {label}
      </label>
      {children({ id, "aria-invalid": Boolean(error), "aria-describedby": describedBy })}
      {error ? (
        <p id={`${id}-error`} role="alert" className="font-mono text-[11px] text-signal-ink">
          ▲ {error}
        </p>
      ) : hint ? (
        <p id={`${id}-hint`} className="text-[12px] text-muted">
          {hint}
        </p>
      ) : null}
    </div>
  );
}

type Common = { label: string; error?: string; hint?: string; wrapperClassName?: string };

export const TextField = forwardRef<HTMLInputElement, Common & InputHTMLAttributes<HTMLInputElement>>(
  function TextField({ label, error, hint, wrapperClassName, className, ...rest }, ref) {
    return (
      <FieldShell label={label} error={error} hint={hint} className={wrapperClassName}>
        {(a11y) => <input ref={ref} className={clsx(control, "h-10", className)} {...a11y} {...rest} />}
      </FieldShell>
    );
  },
);

export const SelectField = forwardRef<HTMLSelectElement, Common & SelectHTMLAttributes<HTMLSelectElement>>(
  function SelectField({ label, error, hint, wrapperClassName, className, children, ...rest }, ref) {
    return (
      <FieldShell label={label} error={error} hint={hint} className={wrapperClassName}>
        {(a11y) => (
          <select ref={ref} className={clsx(control, "h-10 pr-2", className)} {...a11y} {...rest}>
            {children}
          </select>
        )}
      </FieldShell>
    );
  },
);

export const TextAreaField = forwardRef<HTMLTextAreaElement, Common & TextareaHTMLAttributes<HTMLTextAreaElement>>(
  function TextAreaField({ label, error, hint, wrapperClassName, className, ...rest }, ref) {
    return (
      <FieldShell label={label} error={error} hint={hint} className={wrapperClassName}>
        {(a11y) => <textarea ref={ref} rows={3} className={clsx(control, "py-2", className)} {...a11y} {...rest} />}
      </FieldShell>
    );
  },
);

/** Bare search box used in table toolbars. */
export function SearchInput(props: InputHTMLAttributes<HTMLInputElement> & { label: string }) {
  const { label, className, ...rest } = props;
  return (
    <label className={clsx("relative block", className)}>
      <span className="sr-only">{label}</span>
      <span aria-hidden className="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 font-mono text-[12px] text-muted">
        /
      </span>
      <input type="search" className={clsx(control, "h-10 pl-7")} placeholder={label} {...rest} />
    </label>
  );
}

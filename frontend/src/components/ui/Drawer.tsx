import { useEffect, useRef, type ReactNode } from "react";

interface DrawerProps {
  open: boolean;
  onClose: () => void;
  title: string;
  kicker?: string;
  children: ReactNode;
  footer?: ReactNode;
}

/**
 * Side panel built on the native <dialog> element, so focus trapping,
 * Escape to close and the top layer come from the browser for free.
 */
export function Drawer({ open, onClose, title, kicker, children, footer }: DrawerProps) {
  const ref = useRef<HTMLDialogElement>(null);

  useEffect(() => {
    const dialog = ref.current;
    if (!dialog) return;
    if (open && !dialog.open) dialog.showModal();
    if (!open && dialog.open) dialog.close();
  }, [open]);

  return (
    <dialog
      ref={ref}
      onClose={onClose}
      onClick={(e) => {
        if (e.target === ref.current) onClose(); // click on backdrop
      }}
      aria-labelledby="drawer-title"
      className="fixed inset-y-0 right-0 left-auto m-0 h-dvh max-h-none w-full max-w-[520px] border-l-2 border-ink bg-paper p-0 text-ink backdrop:bg-ink/40"
    >
      {open ? (
        <div className="flex h-full flex-col">
          <header className="flex items-start justify-between gap-4 border-b border-ink px-6 py-5">
            <div>
              {kicker ? <p className="label mb-1">{kicker}</p> : null}
              <h2 id="drawer-title" className="display text-[28px]">
                {title}
              </h2>
            </div>
            <button
              type="button"
              onClick={onClose}
              className="label grid h-8 w-8 place-items-center border border-ink text-ink hover:bg-ink hover:text-paper"
              aria-label="Fechar"
            >
              ✕
            </button>
          </header>
          <div className="flex-1 overflow-y-auto px-6 py-6">{children}</div>
          {footer ? <footer className="flex justify-end gap-3 border-t border-ink px-6 py-4">{footer}</footer> : null}
        </div>
      ) : null}
    </dialog>
  );
}

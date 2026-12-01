import { useEffect, useRef, useState } from "react";
import { Link, useNavigate, useSearchParams } from "react-router";
import { AccessNotice, type Notice } from "./AccessNotice";
import { useAuth } from "./useAuth";

const errors: Record<string, Notice> = {
  pending: {
    kind: "pending",
    text: "Sua conta Microsoft foi reconhecida e o pedido de acesso foi registrado. Entre de novo depois que um gestor aprovar.",
  },
  denied: { kind: "denied", text: "Seu acesso ao Lastro não foi liberado. Fale com o responsável pelo sistema." },
  conflict: {
    kind: "error",
    text: "Já existe uma conta com o seu e-mail. Peça ao administrador para vincular o login Microsoft.",
  },
  failed: { kind: "error", text: "Não foi possível concluir o login com a Microsoft. Tente novamente." },
};

/** Landing page after "Entrar com Microsoft". */
export function SsoCallbackPage() {
  const { acceptToken } = useAuth();
  const navigate = useNavigate();
  const [params] = useSearchParams();
  const [notice, setNotice] = useState<Notice | null>(() => errors[params.get("error") ?? ""] ?? null);
  const handled = useRef(false);

  useEffect(() => {
    if (handled.current || notice) return;
    handled.current = true;
    const token = new URLSearchParams(window.location.hash.slice(1)).get("token");
    // Remove the token from the address bar and history right away.
    window.history.replaceState(null, "", window.location.pathname);
    if (!token) {
      setNotice(errors.failed!);
      return;
    }
    acceptToken(token)
      .then(() => navigate("/", { replace: true }))
      .catch(() => setNotice(errors.failed!));
  }, [acceptToken, navigate, notice]);

  return (
    <main className="grid min-h-dvh place-items-center px-6">
      <div className="w-full max-w-[420px]">
        <p className="display mb-6 text-[40px]">Lastro</p>
        {notice ? (
          <>
            <AccessNotice notice={notice} />
            <Link to="/login" className="label mt-6 inline-block text-ink underline underline-offset-4">
              ← Voltar ao login
            </Link>
          </>
        ) : (
          <p className="label animate-pulse">Concluindo login com a Microsoft</p>
        )}
      </div>
    </main>
  );
}

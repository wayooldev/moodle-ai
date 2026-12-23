import { RedirectToSignIn, useAuth, useClerk } from "@clerk/react";
import { useEffect, useState } from "react";
import { Navigate } from "react-router-dom";
import { DashboardClientLayout } from "@/components/dashboard/dashboard-client-layout";
import { Button } from "@/components/ui/button";
import { env } from "@/env";

function AccessClosed() {
  const { signOut } = useClerk();
  return (
    <section className="mx-auto max-w-lg px-4 py-16">
      <h1 className="font-display text-3xl text-[var(--fg)]">Acceso cerrado</h1>
      <p className="mt-3 text-[var(--muted)]">
        Esta aplicación está limitada a una sola cuenta. Cierra sesión y entra
        con la cuenta autorizada.
      </p>
      <Button className="mt-6" onClick={() => void signOut()}>
        Cerrar sesión
      </Button>
    </section>
  );
}

function allowedUser(userId: string | null | undefined) {
  return !env.singleUser || userId === env.allowedClerkUserId;
}

export function RequireAuth({ children }: { children: React.ReactNode }) {
  const { isLoaded, isSignedIn, userId } = useAuth();
  if (!isLoaded) {
    return <p className="p-8 text-[var(--muted)]">Cargando…</p>;
  }
  if (!isSignedIn) {
    return <RedirectToSignIn />;
  }
  if (!allowedUser(userId)) {
    return <AccessClosed />;
  }
  return <>{children}</>;
}

export function DashboardGate() {
  const [target, setTarget] = useState<
    "loading" | "ok" | "onboarding" | "closed"
  >("loading");

  useEffect(() => {
    let cancelled = false;
    fetch("/api/moodle/status")
      .then(async (res) => {
        if (res.status === 401) return "onboarding" as const;
        if (res.status === 403) return "closed" as const;
        const data = (await res.json()) as { connected?: boolean };
        return data.connected ? ("ok" as const) : ("onboarding" as const);
      })
      .then((next) => {
        if (!cancelled) setTarget(next);
      })
      .catch(() => {
        if (!cancelled) setTarget("onboarding");
      });
    return () => {
      cancelled = true;
    };
  }, []);

  if (target === "loading") {
    return <p className="p-8 text-[var(--muted)]">Cargando campus…</p>;
  }
  if (target === "closed") {
    return <AccessClosed />;
  }
  if (target === "onboarding") {
    return <Navigate to="/onboarding" replace />;
  }
  return <DashboardClientLayout />;
}

export function SignedInHomeRedirect() {
  const { isLoaded, isSignedIn, userId } = useAuth();
  const [to, setTo] = useState<string | null>(null);

  useEffect(() => {
    if (!isLoaded || !isSignedIn) return;
    if (!allowedUser(userId)) {
      setTo("/acceso-cerrado");
      return;
    }
    fetch("/api/moodle/status")
      .then(async (res) => {
        if (res.status === 403) {
          setTo("/acceso-cerrado");
          return;
        }
        const data = (await res.json().catch(() => ({}))) as {
          connected?: boolean;
        };
        setTo(data.connected ? "/dashboard" : "/onboarding");
      })
      .catch(() => setTo("/onboarding"));
  }, [isLoaded, isSignedIn, userId]);

  if (!isLoaded || !isSignedIn || !to) return null;
  if (to === "/acceso-cerrado") return <AccessClosed />;
  return <Navigate to={to} replace />;
}

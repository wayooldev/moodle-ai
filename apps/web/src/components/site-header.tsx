import { Link, useLocation } from "react-router-dom";
import { Show, SignInButton, SignUpButton, UserButton } from "@clerk/react";
import { SettingsDialogButton } from "@/components/settings-dialog";
import { Button } from "@/components/ui/button";
import { env } from "@/env";

export function SiteHeader() {
  const pathname = useLocation().pathname;
  if (pathname.startsWith("/dashboard")) {
    return null;
  }

  return (
    <header className="topbar">
      <Link to="/" className="brand">
        Moodle AI
      </Link>
      <nav>
        <Show when="signed-out">
          <SignInButton mode="modal">
            <Button variant="ghost" size="sm">
              Iniciar sesión
            </Button>
          </SignInButton>
          {env.singleUser ? null : (
            <SignUpButton mode="modal">
              <Button size="sm">Crear cuenta</Button>
            </SignUpButton>
          )}
        </Show>
        <Show when="signed-in">
          <Link
            to="/dashboard"
            className="text-sm text-[var(--muted)] transition hover:text-[var(--fg)]"
          >
            Campus
          </Link>
          <SettingsDialogButton />
          <UserButton />
        </Show>
      </nav>
    </header>
  );
}

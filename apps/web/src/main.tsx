import { StrictMode, useEffect } from "react";
import { createRoot } from "react-dom/client";
import { ClerkProvider, useAuth } from "@clerk/react";
import App from "./App";
import { assertPublicEnv, env } from "./env";
import {
  installAuthFetchPatch,
  registerAuthTokenGetter,
} from "./lib/auth-fetch";
import { initPostHog } from "./lib/posthog";
import { initSentry } from "./instrument";
import "./index.css";

initSentry();
initPostHog();
installAuthFetchPatch();

function AuthBridge() {
  const { getToken } = useAuth();
  useEffect(() => {
    registerAuthTokenGetter(() => getToken());
  }, [getToken]);
  return null;
}

const root = document.getElementById("root");
if (!root) {
  throw new Error("Missing #root");
}

try {
  assertPublicEnv();
  createRoot(root).render(
    <StrictMode>
      <ClerkProvider
        publishableKey={env.clerkPublishableKey}
        afterSignOutUrl="/"
      >
        <AuthBridge />
        <App />
      </ClerkProvider>
    </StrictMode>,
  );
} catch (err) {
  const message =
    err instanceof Error ? err.message : "Missing VITE_CLERK_PUBLISHABLE_KEY";
  root.innerHTML = `<pre style="padding:2rem;color:#f88;font:14px/1.4 ui-monospace,monospace">${message}</pre>`;
  throw err;
}

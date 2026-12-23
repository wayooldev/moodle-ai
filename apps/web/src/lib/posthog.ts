import posthog from "posthog-js";
import { env } from "@/env";

export function initPostHog() {
  if (!env.posthogKey) return;
  posthog.init(env.posthogKey, {
    api_host: env.posthogHost,
    capture_pageview: true,
    persistence: "localStorage",
  });
}

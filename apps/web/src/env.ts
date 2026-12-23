const publishableKey =
  (import.meta.env.VITE_CLERK_PUBLISHABLE_KEY as string | undefined)?.trim() ||
  "";
const allowedClerkUserId =
  (import.meta.env.VITE_ALLOWED_CLERK_USER_ID as string | undefined)?.trim() ||
  "";

export const env = {
  clerkPublishableKey: publishableKey,
  allowedClerkUserId,
  singleUser: allowedClerkUserId !== "",
  apiBaseUrl: (
    (import.meta.env.VITE_API_BASE_URL as string | undefined) || ""
  ).replace(/\/$/, ""),
  sentryDsn:
    (import.meta.env.VITE_SENTRY_DSN as string | undefined)?.trim() || "",
  posthogKey:
    (import.meta.env.VITE_POSTHOG_KEY as string | undefined)?.trim() || "",
  posthogHost:
    (import.meta.env.VITE_POSTHOG_HOST as string | undefined)?.trim() ||
    "https://us.i.posthog.com",
};

export function assertPublicEnv() {
  if (!env.clerkPublishableKey.startsWith("pk_")) {
    throw new Error("Missing VITE_CLERK_PUBLISHABLE_KEY");
  }
}

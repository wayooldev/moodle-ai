import * as Sentry from "@sentry/react";
import { env } from "@/env";

export function initSentry() {
  if (!env.sentryDsn) return;
  Sentry.init({
    dsn: env.sentryDsn,
    sendDefaultPii: false,
    beforeSend(event) {
      if (event.request?.headers) {
        for (const key of Object.keys(event.request.headers)) {
          if (/authorization|cookie|x-api-key/i.test(key)) {
            event.request.headers[key] = "[Redacted]";
          }
        }
      }
      return event;
    },
  });
}

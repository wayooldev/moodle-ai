import path from "node:path";
import { fileURLToPath } from "node:url";
import tailwindcss from "@tailwindcss/vite";
import react from "@vitejs/plugin-react";
import { defineConfig, loadEnv } from "vite";

const rootDir = path.dirname(fileURLToPath(import.meta.url));

export default defineConfig(({ mode, command }) => {
  const env = loadEnv(mode, rootDir, "");
  const proxyTarget = env.VITE_API_PROXY_TARGET || "http://127.0.0.1:8095";
  if (command === "build") {
    const key = (env.VITE_CLERK_PUBLISHABLE_KEY || "").trim();
    if (!key.startsWith("pk_")) {
      throw new Error("Missing VITE_CLERK_PUBLISHABLE_KEY");
    }
  }

  return {
    plugins: [react(), tailwindcss()],
    resolve: {
      alias: {
        "@": path.resolve(rootDir, "src"),
      },
    },
    server: {
      port: 5173,
      proxy: {
        "/api": {
          target: proxyTarget,
          changeOrigin: true,
        },
      },
    },
    preview: {
      port: 4174,
      proxy: {
        "/api": {
          target: proxyTarget,
          changeOrigin: true,
        },
      },
    },
  };
});

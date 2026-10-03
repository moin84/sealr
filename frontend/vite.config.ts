import path from "node:path";
import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";
import tailwindcss from "@tailwindcss/vite";
import { precompress } from "./build/precompress";

export default defineConfig({
  plugins: [react(), tailwindcss(), precompress()],
  resolve: {
    alias: { "@": path.resolve(import.meta.dirname, "./src") },
  },
  server: {
    // Same-origin in development: the Go server handles /api.
    proxy: { "/api": "http://localhost:8080" },
  },
  build: {
    // Embedded into the Go binary via backend/internal/web.
    outDir: "../backend/internal/web/dist",
    emptyOutDir: true,
    sourcemap: false,
    rolldownOptions: {
      output: {
        // Libraries change far less often than the app: keep them in their own
        // long-cached file so an upgrade only re-downloads app code.
        codeSplitting: {
          groups: [
            {
              name: "vendor",
              // Only what every page needs; e.g. @tanstack/react-table stays with the project page.
              test: /node_modules[\\/](react|react-dom|scheduler|@tanstack[\\/](?!react-table|table-core)[^\\/]+)[\\/]/,
            },
          ],
        },
      },
    },
  },
});

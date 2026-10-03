import path from "node:path";
import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";
import tailwindcss from "@tailwindcss/vite";

export default defineConfig({
  plugins: [react(), tailwindcss()],
  resolve: {
    alias: { "@": path.resolve(__dirname, "./src") },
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
  },
});

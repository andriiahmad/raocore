import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";

// Hasil build ditaruh di ../web, folder yang disajikan Caddy.
export default defineConfig({
  plugins: [react()],
  build: { outDir: "../web", emptyOutDir: true },
});

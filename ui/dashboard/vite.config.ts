import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";
import tailwindcss from "@tailwindcss/vite";

// The dashboard is served by Go at /disiscanner/ui/ and embedded from ../dist.
export default defineConfig({
  base: "/disiscanner/ui/",
  plugins: [react(), tailwindcss()],
  build: {
    outDir: "../dist",
    emptyOutDir: true,
    assetsInlineLimit: 0, // keep fonts as files so they cache
  },
  server: {
    proxy: {
      "/disiscanner/api": "http://localhost:9090",
      "/disiscanner/ws": { target: "ws://localhost:9090", ws: true },
    },
  },
});

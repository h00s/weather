import tailwindcss from "@tailwindcss/vite";
import adapter from "@sveltejs/adapter-static";
import { sveltekit } from "@sveltejs/kit/vite";
import { defineConfig } from "vitest/config";

export default defineConfig({
  plugins: [
    tailwindcss(),
    sveltekit({
      // SPA: every route falls back to the client shell, which the Go server serves.
      adapter: adapter({ fallback: "index.html" }),
      // A phone keeps the app open for days and rarely navigates: poll for a new deploy, and the
      // root layout reloads into it the next time the page is shown.
      version: { pollInterval: 15 * 60_000 },
      // Written into index.html as a <meta> tag, with the hash of SvelteKit's inline boot script, so
      // injected markup can't run a script. Everything comes from this origin. frame-ancestors has
      // no effect in a <meta>; the backend's secure middleware sends it.
      csp: {
        mode: "hash",
        directives: {
          "default-src": ["self"],
          "script-src": ["self"],
          "style-src": ["self", "unsafe-inline"], // style attributes and style: directives
          // Vite inlines the weather icons as data: URLs, and the reduced-motion stills fetch them
          // (helpers/svg.ts) to strip their animation.
          "img-src": ["self", "data:"],
          "connect-src": ["self", "data:"],
          "object-src": ["none"],
          "base-uri": ["self"],
        },
      },
      compilerOptions: {
        // Runes everywhere except in libraries (the default in Svelte 6).
        runes: ({ filename }) => (filename.split(/[/\\]/).includes("node_modules") ? undefined : true),
      },
    }),
  ],
  test: {
    include: ["src/**/*.test.ts"],
    environment: "node",
  },
  server: {
    // Same origin in development too: the browser talks only to Vite, which forwards /api to the
    // Go server. The object form keeps Host intact, which the backend's csrf middleware checks.
    proxy: {
      "/api": { target: "http://localhost:3000" },
    },
  },
});

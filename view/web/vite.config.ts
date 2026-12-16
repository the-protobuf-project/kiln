import adapter from "@sveltejs/adapter-static"
import { sveltekit } from "@sveltejs/kit/vite"
import { defineConfig } from "vite"

// The build is one HTML file that works when it is opened from disk: code and
// styles are inline, and the address after the # is the only one it reads.
// Package view embeds it and fills in {{title}} and {{graph}}.
export default defineConfig({
  plugins: [
    sveltekit({
      compilerOptions: { runes: ({ filename }) => (filename.includes("node_modules") ? undefined : true) },
      adapter: adapter({ pages: "../dist", assets: "../dist", fallback: "index.html" }),
      output: { bundleStrategy: "inline" },
      router: { type: "hash" },
      version: { name: "kiln" }, // the default is the time, which would change every build
    }),
  ],
})

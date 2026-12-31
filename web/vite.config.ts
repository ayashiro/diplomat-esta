import { defineConfig } from "vitest/config";

export default defineConfig({
  server: { proxy: { "/api": "http://127.0.0.1:8080" } },
  test: {
    environment: "jsdom",
    coverage: {
      include: ["src/**/*.ts"],
      // The entry point only wires the app to the page.
      exclude: ["src/main.ts", "src/**/*.test.ts"],
      thresholds: { 100: true },
    },
  },
});

import { defineConfig } from "orval";

export default defineConfig({
  api: {
    input: "../../backend/api/api/openapi.yml",
    output: {
      mode: "tags-split",
      target: "src/lib/api/gen/endpoints.ts",
      schemas: "src/lib/api/gen/model",
      client: "react-query",
      baseUrl: "/api/v1",
      override: {
        fetch: { includeHttpResponseReturnType: false },
        mutator: { path: "src/lib/api/fetcher.ts", name: "customFetch" },
        query: { useInfinite: true, useInfiniteQueryParam: "cursor" },
      },
    },
  },
  zod: {
    input: "../../backend/api/api/openapi.yml",
    output: { mode: "single", client: "zod", target: "src/lib/api/gen/zod.ts" },
  },
});

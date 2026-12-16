import { expect, it } from "vitest";
import { router } from "./router";

it("registers the pipeline and data-source admin routes", () => {
  const paths = Object.keys(router.routesByPath);
  expect(paths).toEqual(expect.arrayContaining(["/admin/pipelines", "/admin/pipelines/$id", "/admin/integrations"]));
});

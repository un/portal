import { describe, expect, it } from "vitest";

import { scopeSummary } from "./scope";

describe("scopeSummary", () => {
  it("documents the foundational behavior", () => {
    expect(scopeSummary()).toContain("TCP-only");
    expect(scopeSummary()).toContain("on-demand connect");
    expect(scopeSummary()).toContain("15-minute warm idle reuse");
  });
});

import { describe, expect, it } from "vitest";

import { redactSensitiveText } from "@/lib/redaction";

describe("web redaction", () => {
  it("redacts bearer and query token values", () => {
    const value = "Authorization: Bearer token_live_123 access_token=at_live_456";
    const masked = redactSensitiveText(value);

    expect(masked).toContain("<redacted>");
    expect(masked).not.toContain("token_live_123");
    expect(masked).not.toContain("at_live_456");
  });
});

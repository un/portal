import { describe, expect, it } from "vitest";

import { buildOnboardingPreview, createControlPlaneStore } from "./control-plane";

describe("control-plane auth and onboarding", () => {
  it("executes login, network creation, and node enrollment", () => {
    const store = createControlPlaneStore();
    const session = store.login({ email: "ava@tidyplanet.test", password: "opencode-demo" });
    const network = store.createNetwork({
      sessionId: session.id,
      name: "Payments Core",
      cidr: "10.24.0.0/24",
    });
    const enrollment = store.enrollNode({
      sessionId: session.id,
      networkId: network.id,
      displayName: "orders-api-sfo-1",
    });

    expect(network.orgId).toBe(session.orgId);
    expect(enrollment.node.networkId).toBe(network.id);
    expect(enrollment.cliCommand).toContain("remcode-agent enroll");
  });

  it("rejects invalid login credentials", () => {
    const store = createControlPlaneStore();

    expect(() => {
      store.login({ email: "ava@tidyplanet.test", password: "wrong-password" });
    }).toThrow("invalid_credentials");
  });

  it("builds a deterministic onboarding preview", () => {
    const preview = buildOnboardingPreview();

    expect(preview.network.name).toBe("Payments Core");
    expect(preview.enrollment.node.displayName).toBe("orders-api-sfo-1");
    expect(preview.enrollment.cliCommand).toContain(preview.network.id);
  });
});

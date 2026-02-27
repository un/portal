import { describe, expect, it } from "vitest";

import { buildPolicyMonitoringPreview, createControlPlaneStore } from "./control-plane";

describe("control-plane policy and monitoring", () => {
  it("persists policy updates on canonical mapping key", () => {
    const store = createControlPlaneStore();
    const session = store.login({ email: "ava@tidyplanet.test", password: "opencode-demo" });
    const network = store.createNetwork({
      sessionId: session.id,
      name: "Core APIs",
      cidr: "10.40.0.0/24",
    });

    const first = store.upsertPolicy({
      sessionId: session.id,
      networkId: network.id,
      serverNodeId: "node_orders-1",
      remotePort: 5432,
      action: "allow",
    });

    const second = store.upsertPolicy({
      sessionId: session.id,
      networkId: network.id,
      serverNodeId: "node_orders-1",
      remotePort: 5432,
      action: "deny",
    });

    expect(second.id).toBe(first.id);
    expect(store.listPolicies(session.id)).toHaveLength(1);
    expect(store.listPolicies(session.id)[0]?.action).toBe("deny");
  });

  it("exposes active ports and audit records", () => {
    const preview = buildPolicyMonitoringPreview();

    expect(preview.activePort.remotePort).toBe(5432);
    expect(preview.activePort.status).toBe("active");
    expect(preview.audits.some((event) => event.action.startsWith("policy."))).toBe(true);
  });
});

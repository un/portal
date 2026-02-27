import { describe, expect, it } from "vitest";

import { createControlPlaneStore } from "./control-plane";

describe("admin workflow integrations", () => {
  it("covers auth, policy update, and revocation action chain", () => {
    const store = createControlPlaneStore();

    const session = store.login({ email: "ava@tidyplanet.test", password: "opencode-demo" });
    const network = store.createNetwork({
      sessionId: session.id,
      name: "Prod API",
      cidr: "10.12.0.0/24",
    });
    const enrollment = store.enrollNode({
      sessionId: session.id,
      networkId: network.id,
      displayName: "api-us-west-2a",
    });

    store.upsertPolicy({
      sessionId: session.id,
      networkId: network.id,
      serverNodeId: enrollment.node.id,
      remotePort: 443,
      action: "allow",
    });
    const updatedRule = store.upsertPolicy({
      sessionId: session.id,
      networkId: network.id,
      serverNodeId: enrollment.node.id,
      remotePort: 443,
      action: "deny",
    });

    store.reportActivePort({
      sessionId: session.id,
      networkId: network.id,
      serverNodeId: enrollment.node.id,
      remotePort: 443,
      status: "active",
      leaseExpiresAt: new Date(Date.now() + 120_000).toISOString(),
    });

    const revokedNode = store.revokeNode({
      sessionId: session.id,
      nodeId: enrollment.node.id,
      reason: "credential rotation",
    });

    expect(updatedRule.action).toBe("deny");
    expect(store.listPolicies(session.id)).toHaveLength(1);
    expect(revokedNode.state).toBe("revoked");
    expect(store.listActivePorts(session.id)[0]?.status).toBe("draining");
    expect(store.listAuditEvents(session.id).some((event) => event.action === "node.revoked")).toBe(true);
  });
});

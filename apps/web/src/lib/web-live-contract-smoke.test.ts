import { describe, expect, it } from "vitest";

import { createControlApiClient } from "@/lib/control-api";

type LiveHarness = {
  endpoint: string;
  accessToken: string;
  networkId?: string;
  serverNodeId?: string;
  remotePort?: number;
};

describe("web live contract smoke", () => {
  const harnessResult = readLiveHarness();
  const liveEnabled = !("skip" in harnessResult);
  const harness = "skip" in harnessResult ? undefined : harnessResult;
  const hasReadFixtures = Boolean(harness?.networkId);
  const hasWriteFixtures = Boolean(harness?.networkId) && Boolean(harness?.serverNodeId) && Boolean(harness?.remotePort);

  const liveRead = hasReadFixtures ? it : it.skip;
  liveRead("validates live read contracts", async () => {
    if ("skip" in harnessResult) {
      return;
    }
    const harness = harnessResult;

    if (!harness.networkId) {
      return;
    }

    const client = createControlApiClient({
      baseUrl: harness.endpoint,
    });

    const session = await client.validateSession(harness.accessToken);
    expect(session.identity.org_id).not.toEqual("");

    const policies = await client.listPolicies(harness.accessToken, harness.networkId);
    expect(Array.isArray(policies.items)).toBe(true);

    const active = await client.listActivePorts(harness.accessToken, {
      network_id: harness.networkId,
    });
    expect(Array.isArray(active.items)).toBe(true);

    const audit = await client.listAuditEvents(harness.accessToken, {
      network_id: harness.networkId,
      limit: 20,
    });
    expect(Array.isArray(audit.items)).toBe(true);
  });

  const liveWrite = hasWriteFixtures ? it : it.skip;
  liveWrite("validates live write contracts", async () => {
    if ("skip" in harnessResult) {
      return;
    }
    const harness = harnessResult;

    if (!harness.networkId || !harness.serverNodeId || !harness.remotePort) {
      return;
    }

    const client = createControlApiClient({
      baseUrl: harness.endpoint,
    });

    const action = (process.env.LIVE_WEB_POLICY_ACTION ?? "allow") === "deny" ? "deny" : "allow";
    const updated = await client.upsertPolicy(harness.accessToken, {
      network_id: harness.networkId,
      server_node_id: harness.serverNodeId,
      remote_port: harness.remotePort,
      action,
    });
    expect(updated.policy.network_id).toBe(harness.networkId);
    expect(updated.policy.server_node_id).toBe(harness.serverNodeId);
    expect(updated.policy.remote_port).toBe(harness.remotePort);
    expect(updated.policy.action).toBe(action);
  });

  if (!liveEnabled && "skip" in harnessResult) {
    it("reports live-env skip reason", () => {
      expect(harnessResult.skip).toContain("SKIP (live env not configured)");
    });
  }
});

function readLiveHarness(): LiveHarness | { skip: string } {
  if ((process.env.LIVE_BACKEND_E2E ?? "").trim() !== "1") {
    return {
      skip: "SKIP (live env not configured): LIVE_BACKEND_E2E is not set to 1",
    };
  }

  const endpoint = (process.env.LIVE_CONTROL_BACKEND_ENDPOINT ?? "").trim();
  if (endpoint === "") {
    return {
      skip: "SKIP (live env not configured): LIVE_CONTROL_BACKEND_ENDPOINT is required",
    };
  }

  const accessToken = (process.env.LIVE_WEB_ACCESS_TOKEN ?? process.env.LIVE_CONTROL_BACKEND_TOKEN ?? "").trim();
  if (accessToken === "") {
    return {
      skip: "SKIP (live env not configured): LIVE_WEB_ACCESS_TOKEN or LIVE_CONTROL_BACKEND_TOKEN is required",
    };
  }

  const networkId = (process.env.LIVE_WEB_NETWORK_ID ?? process.env.LIVE_CONTROL_BACKEND_NETWORK_ID ?? "").trim() || undefined;
  const serverNodeId = (process.env.LIVE_WEB_SERVER_NODE_ID ?? process.env.LIVE_CONTROL_BACKEND_SERVER_NODE_ID ?? "").trim() || undefined;
  const remotePortRaw = (process.env.LIVE_WEB_REMOTE_PORT ?? process.env.LIVE_CONTROL_BACKEND_REMOTE_PORT ?? "").trim();
  const remotePort = remotePortRaw === "" ? undefined : Number.parseInt(remotePortRaw, 10);

  return {
    endpoint,
    accessToken,
    networkId,
    serverNodeId,
    remotePort: Number.isInteger(remotePort) && (remotePort ?? 0) > 0 ? remotePort : undefined,
  };
}

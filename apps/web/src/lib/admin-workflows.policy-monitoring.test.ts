import { describe, expect, it } from "vitest";

import { applyOptimisticPolicyUpdate, reduceActivePortEvents } from "@/lib/admin-workflows";
import type { ActivePort, Policy } from "@/lib/control-api";

describe("policy and monitoring reducers", () => {
  it("applies optimistic policy updates and preserves rollback snapshot", () => {
    const existing: Policy[] = [
      {
        org_id: "org_a",
        network_id: "net_a",
        server_node_id: "node_a",
        remote_port: 443,
        action: "allow",
        updated_by: "user_1",
        updated_at: "2026-02-28T20:00:00Z",
      },
    ];

    const updated = applyOptimisticPolicyUpdate(
      existing,
      {
        network_id: "net_a",
        server_node_id: "node_a",
        remote_port: 443,
        action: "deny",
      },
      "user_2",
      "2026-03-01T00:00:00Z",
    );

    expect(updated.optimistic[0]?.action).toBe("deny");
    expect(updated.optimistic[0]?.updated_by).toBe("user_2");
    expect(updated.rollback[0]?.action).toBe("allow");
  });

  it("ignores out-of-order subscription updates", () => {
    const existing: ActivePort[] = [
      {
        key: {
          org_id: "org_a",
          network_id: "net_a",
          server_node_id: "node_1",
          remote_port: 443,
        },
        advertiser: "node_1",
        lease_id: "lease_1",
        status: "active",
      },
    ];

    const upsertPayloadNew = Buffer.from(
      JSON.stringify({
        key: {
          org_id: "org_a",
          network_id: "net_a",
          server_node_id: "node_1",
          remote_port: 443,
        },
        advertiser: "node_1",
        lease_id: "lease_2",
        status: "warm_idle",
      }),
      "utf-8",
    ).toString("base64");
    const upsertPayloadOld = Buffer.from(
      JSON.stringify({
        key: {
          org_id: "org_a",
          network_id: "net_a",
          server_node_id: "node_1",
          remote_port: 443,
        },
        advertiser: "node_1",
        lease_id: "lease_3",
        status: "draining",
      }),
      "utf-8",
    ).toString("base64");

    const reduced = reduceActivePortEvents(existing, [
      {
        topic: "active-port.upsert",
        version: "12",
        payload_base64: upsertPayloadNew,
      },
      {
        topic: "active-port.upsert",
        version: "11",
        payload_base64: upsertPayloadOld,
      },
    ]);

    expect(reduced.items).toHaveLength(1);
    expect(reduced.items[0]?.lease_id).toBe("lease_2");
    expect(reduced.items[0]?.status).toBe("warm_idle");
    expect(reduced.cursor).toBe("11");
  });

  it("converts active ports to draining on revoke events", () => {
    const existing: ActivePort[] = [
      {
        key: {
          org_id: "org_a",
          network_id: "net_a",
          server_node_id: "node_1",
          remote_port: 5432,
        },
        advertiser: "node_1",
        lease_id: "lease_1",
        status: "active",
      },
    ];

    const reduced = reduceActivePortEvents(existing, [
      {
        topic: "token.revoke",
        version: "21",
        payload_base64: Buffer.from("{}", "utf-8").toString("base64"),
      },
    ]);

    expect(reduced.items[0]?.status).toBe("draining");
    expect(reduced.cursor).toBe("21");
  });
});

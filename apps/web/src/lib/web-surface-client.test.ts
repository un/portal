import { describe, expect, it } from "vitest";

import { WebSurfaceError, createWebSurfaceClient } from "@/lib/web-surface-client";

describe("web surface client boundary", () => {
  it("calls internal onboarding route without leaking transport details", async () => {
    const requests: Array<{ url: string; init?: RequestInit }> = [];
    const client = createWebSurfaceClient({
      fetchImpl: async (url, init) => {
        requests.push({ url: String(url), init });
        return new Response(
          JSON.stringify({
            network: {
              id: "net_1",
              org_id: "org_a",
              name: "Payments",
              cidr: "10.0.0.0/24",
              created_by: "ava",
              created_at: "2026-03-01T00:00:00Z",
            },
          }),
          {
            status: 200,
            headers: { "content-type": "application/json" },
          },
        );
      },
    });

    const response = await client.createNetwork({
      name: "Payments",
      cidr: "10.0.0.0/24",
    });

    expect(response.network.id).toBe("net_1");
    expect(requests[0]?.url).toBe("/api/web/onboarding/network");
    expect(requests[0]?.init?.method).toBe("POST");
  });

  it("throws typed web surface errors on API failures", async () => {
    const client = createWebSurfaceClient({
      fetchImpl: async () =>
        new Response(JSON.stringify({ error: "policy denied: token=secret-live-token" }), {
          status: 403,
          headers: {
            "content-type": "application/json",
          },
        }),
    });

    await expect(
      client.upsertPolicy({
        network_id: "net_1",
        server_node_id: "node_1",
        remote_port: 443,
        action: "deny",
      }),
    ).rejects.toMatchObject({
      name: "WebSurfaceError",
      status: 403,
      message: "policy denied: <redacted>",
    });
  });

  it("recovers deterministically after a transient control-plane outage", async () => {
    let calls = 0;
    const client = createWebSurfaceClient({
      fetchImpl: async () => {
        calls += 1;
        if (calls === 1) {
          return new Response(JSON.stringify({ error: "control backend unavailable token=transient-token" }), {
            status: 503,
            headers: {
              "content-type": "application/json",
            },
          });
        }

        return new Response(
          JSON.stringify({
            items: [
              {
                id: "policy_1",
                network_id: "net_1",
                server_node_id: "node_1",
                remote_port: 443,
                action: "allow",
                created_at: "2026-03-01T00:00:00Z",
                updated_at: "2026-03-01T00:00:00Z",
              },
            ],
          }),
          {
            status: 200,
            headers: {
              "content-type": "application/json",
            },
          },
        );
      },
    });

    await expect(client.listPolicies("net_1")).rejects.toMatchObject({
      name: "WebSurfaceError",
      status: 503,
      message: "control backend unavailable <redacted>",
    });

    await expect(client.listPolicies("net_1")).resolves.toMatchObject({
      items: [{ id: "policy_1", action: "allow" }],
    });
  });
});

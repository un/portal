import { describe, expect, it } from "vitest";

import { createControlApiClient, parseEventStream } from "@/lib/control-api";

describe("control api client boundary", () => {
  it("pins api-v1 contract and sends auth header", async () => {
    const calls: Array<{ url: string; init?: RequestInit }> = [];
    const fetchImpl: typeof fetch = async (input, init) => {
      calls.push({ url: String(input), init });
      return new Response(JSON.stringify({ identity: { org_id: "org_a", node_id: "node_1", subject: "user_1" } }), {
        status: 200,
        headers: {
          "content-type": "application/json",
        },
      });
    };

    const client = createControlApiClient({
      baseUrl: "http://backend.test",
      fetchImpl,
    });

    const session = await client.validateSession("at_test");
    expect(client.contractVersion).toBe("api-v1");
    expect(session.identity.org_id).toBe("org_a");
    expect(calls[0]?.url).toBe("http://backend.test/v1/auth/session");
    expect(calls[0]?.init?.headers).toBeInstanceOf(Headers);
    const headers = calls[0]?.init?.headers as Headers;
    expect(headers.get("authorization")).toBe("Bearer at_test");
    expect(headers.get("x-portal-api-version")).toBe("api-v1");
  });

  it("maps error envelope into typed control api errors", async () => {
    const client = createControlApiClient({
      baseUrl: "http://backend.test",
      fetchImpl: async () =>
        new Response(
          JSON.stringify({
            error: {
              code: "POLICY_DENIED",
              message: "policy denied",
              retry: "NEVER",
              op: "policy.upsert",
              request_id: "req_123",
            },
          }),
          {
            status: 403,
            headers: {
              "content-type": "application/json",
            },
          },
        ),
    });

    await expect(
      client.upsertPolicy("at_test", {
        network_id: "net_1",
        server_node_id: "node_1",
        remote_port: 443,
        action: "deny",
      }),
    ).rejects.toMatchObject({
      code: "POLICY_DENIED",
      retry: "NEVER",
      op: "policy.upsert",
      status: 403,
      requestId: "req_123",
    });
  });

  it("parses subscription event-stream batches", () => {
    const raw = [
      "event: update",
      'data: {"topic":"active-port.upsert","version":"12","payload_base64":"e30="}',
      "",
      "event: update",
      'data: {"topic":"token.revoke","version":"13","payload_base64":"e30="}',
    ].join("\n");

    const events = parseEventStream(raw);
    expect(events).toHaveLength(2);
    expect(events[0]?.topic).toBe("active-port.upsert");
    expect(events[1]?.topic).toBe("token.revoke");
  });
});

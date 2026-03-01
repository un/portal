import { describe, expect, it } from "vitest";

import {
  createNetwork,
  enrollNode,
  loadAuditFeed,
  loadMonitoringSnapshot,
  loadPolicies,
  loginOperator,
  revokeNode,
  savePolicy,
} from "@/lib/admin-workflows";
import { ControlApiError, type ControlApiClient, type Policy } from "@/lib/control-api";
import type { CookieStoreLike } from "@/lib/session";

class MemoryCookies implements CookieStoreLike {
  private readonly values = new Map<string, string>();

  get(name: string) {
    const value = this.values.get(name);
    if (!value) {
      return undefined;
    }
    return { value };
  }

  set(name: string, value: string) {
    this.values.set(name, value);
  }

  delete(name: string) {
    this.values.delete(name);
  }
}

describe("admin workflow integrations", () => {
  it("covers login, onboarding, policy, monitoring, audit, and revoke happy path", async () => {
    const cookies = new MemoryCookies();
    const client = createMockClient();
    const deps = { client, cookieStore: cookies };

    const login = await loginOperator(deps, {
      authCode: "auth-good",
      redirectUri: "http://localhost:3000/login/callback",
    });
    expect(login.identity.org_id).toBe("org_a");

    const network = await createNetwork(deps, {
      name: "Payments Core",
      cidr: "10.24.0.0/24",
    });
    expect(network.org_id).toBe("org_a");

    const enrollment = await enrollNode(deps, {
      network_id: network.id,
      display_name: "orders-api-sfo-1",
    });
    expect(enrollment.node.network_id).toBe(network.id);

    const firstPolicy = await savePolicy(deps, {
      network_id: network.id,
      server_node_id: enrollment.node.id,
      remote_port: 443,
      action: "allow",
    });
    expect(firstPolicy.action).toBe("allow");

    const secondPolicy = await savePolicy(deps, {
      network_id: network.id,
      server_node_id: enrollment.node.id,
      remote_port: 443,
      action: "deny",
    });
    expect(secondPolicy.action).toBe("deny");

    const policies = await loadPolicies(deps, network.id);
    expect(policies).toHaveLength(1);
    expect(policies[0]?.action).toBe("deny");

    const monitoring = await loadMonitoringSnapshot(deps, {
      network_id: network.id,
      cursor: "1",
    });
    expect(monitoring.connected).toBe(true);
    expect(monitoring.items[0]?.status).toBe("draining");

    const audit = await loadAuditFeed(deps, {
      network_id: network.id,
      limit: 25,
    });
    expect(audit.items.some((event) => event.action === "policy.updated")).toBe(true);

    const revoked = await revokeNode(deps, {
      node_id: enrollment.node.id,
      reason: "credential rotation",
      network_id: network.id,
    });
    expect(revoked.state).toBe("revoked");
    expect(revoked.monitoring.items[0]?.status).toBe("draining");
  });

  it("covers login and policy failure paths and monitoring disconnect", async () => {
    const cookies = new MemoryCookies();
    const client = createMockClient();
    const deps = { client, cookieStore: cookies };

    await expect(
      loginOperator(deps, {
        authCode: "auth-bad",
        redirectUri: "http://localhost:3000/login/callback",
      }),
    ).rejects.toMatchObject({ code: "AUTH_INVALID_TOKEN" });

    await loginOperator(deps, {
      authCode: "auth-good",
      redirectUri: "http://localhost:3000/login/callback",
    });

    await expect(
      savePolicy(deps, {
        network_id: "net_policy_denied",
        server_node_id: "node_1",
        remote_port: 443,
        action: "deny",
      }),
    ).rejects.toMatchObject({ code: "POLICY_DENIED" });

    const monitoring = await loadMonitoringSnapshot(deps, {
      network_id: "net_timeout",
      cursor: "8",
    });
    expect(monitoring.connected).toBe(false);
    expect(monitoring.disconnectedReason).toContain("subscription timeout");
  });
});

function createMockClient(): ControlApiClient {
  const policies = new Map<string, Policy>();
  const tokens = new Map<string, { org_id: string; node_id: string; subject: string }>();
  tokens.set("at_good", {
    org_id: "org_a",
    node_id: "node_operator",
    subject: "ava",
  });

  return {
    contractVersion: "api-v1",
    async loginStart() {
      return {
        login_url: "https://issuer.test/login",
        state: "state_good",
        expires_at: "2026-03-01T00:00:00Z",
      };
    },
    async loginExchange(state: string, authCode: string) {
      if (state !== "state_good" || authCode !== "auth-good") {
        throw new ControlApiError({
          code: "AUTH_INVALID_TOKEN",
          retry: "NEVER",
          op: "auth.exchange",
          status: 401,
          message: "invalid auth code",
        });
      }
      return {
        access_token: "at_good",
        refresh_token: "rt_good",
        expires_in_seconds: 900,
      };
    },
    async refreshSession(refreshToken: string) {
      if (refreshToken !== "rt_good") {
        throw new ControlApiError({
          code: "AUTH_INVALID_TOKEN",
          retry: "NEVER",
          op: "auth.refresh",
          status: 401,
          message: "invalid refresh token",
        });
      }
      return {
        access_token: "at_good",
        refresh_token: "rt_good",
        expires_in_seconds: 900,
      };
    },
    async validateSession(accessToken: string) {
      const identity = tokens.get(accessToken);
      if (!identity) {
        throw new ControlApiError({
          code: "AUTH_INVALID_TOKEN",
          retry: "NEVER",
          op: "auth.validate",
          status: 401,
          message: "invalid access token",
        });
      }
      return { identity };
    },
    async createNetwork() {
      return {
        network: {
          id: "net_a",
          org_id: "org_a",
          name: "Payments Core",
          cidr: "10.24.0.0/24",
          created_by: "ava",
          created_at: "2026-03-01T00:00:00Z",
        },
      };
    },
    async enrollNode(_accessToken: string, input: { network_id: string; display_name: string }) {
      return {
        node: {
          id: "node_orders_api",
          org_id: "org_a",
          network_id: input.network_id,
          display_name: input.display_name,
          state: "pending",
          created_at: "2026-03-01T00:01:00Z",
        },
        bootstrap_token: "boot_123",
        cli_command: "agent enroll --bootstrap-token boot_123",
      };
    },
    async listPolicies(_accessToken: string, networkId: string) {
      return {
        items: [...policies.values()].filter((item) => item.network_id === networkId),
      };
    },
    async upsertPolicy(_accessToken: string, input: { network_id: string; server_node_id: string; remote_port: number; action: "allow" | "deny" }) {
      if (input.network_id === "net_policy_denied") {
        throw new ControlApiError({
          code: "POLICY_DENIED",
          retry: "NEVER",
          op: "policy.upsert",
          status: 403,
          message: "policy denied",
        });
      }
      const key = `${input.network_id}:${input.server_node_id}:${input.remote_port}`;
      const policy: Policy = {
        org_id: "org_a",
        network_id: input.network_id,
        server_node_id: input.server_node_id,
        remote_port: input.remote_port,
        action: input.action,
        updated_by: "ava",
        updated_at: "2026-03-01T00:02:00Z",
      };
      policies.set(key, policy);
      return { policy };
    },
    async listActivePorts(_accessToken: string, input: { network_id: string }) {
      if (input.network_id === "net_timeout") {
        return {
          items: [],
        };
      }
      return {
        items: [
          {
            key: {
              org_id: "org_a",
              network_id: input.network_id,
              server_node_id: "node_orders_api",
              remote_port: 443,
            },
            advertiser: "node_orders_api",
            lease_id: "lease_1",
            status: "active",
          },
        ],
      };
    },
    async listAuditEvents() {
      return {
        items: [
          {
            id: "audit_1",
            org_id: "org_a",
            actor: "ava",
            action: "policy.updated",
            target: "node_orders_api:443",
            detail: "set deny",
            created_at: "2026-03-01T00:03:00Z",
          },
        ],
      };
    },
    async readSubscriptionBatch(_accessToken: string, input: { network_id: string }) {
      if (input.network_id === "net_timeout") {
        throw new ControlApiError({
          code: "TIMEOUT",
          retry: "BACKOFF",
          op: "events.subscribe",
          status: 408,
          message: "subscription timeout",
        });
      }
      return [
        {
          topic: "token.revoke",
          version: "9",
          payload_base64: Buffer.from("{}", "utf-8").toString("base64"),
        },
      ];
    },
    async revokeNode(_accessToken: string, nodeId: string) {
      return {
        node: {
          id: nodeId,
          org_id: "org_a",
          network_id: "net_a",
          display_name: "orders-api-sfo-1",
          state: "revoked",
          created_at: "2026-03-01T00:01:00Z",
        },
      };
    },
  };
}

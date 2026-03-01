import { describe, expect, it } from "vitest";

import { ControlApiError, type ControlApiClient } from "@/lib/control-api";
import {
  AuthRequiredError,
  ORG_SCOPE_COOKIE,
  REFRESH_COOKIE,
  SESSION_COOKIE,
  TenantScopeError,
  requireSession,
  writeSessionCookies,
} from "@/lib/session";

class MemoryCookies {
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

describe("session middleware helpers", () => {
  it("throws auth-required when access cookie is missing", async () => {
    const cookies = new MemoryCookies();
    const client = createSessionClient();

    await expect(requireSession(client, cookies, { allowRefresh: true })).rejects.toBeInstanceOf(AuthRequiredError);
  });

  it("refreshes expired session and rewrites cookies", async () => {
    const cookies = new MemoryCookies();
    writeSessionCookies(cookies, {
      accessToken: "at_expired",
      refreshToken: "rt_good",
      identity: {
        org_id: "org_a",
        node_id: "node_operator",
        subject: "ava",
      },
    });

    const client = createSessionClient();
    const session = await requireSession(client, cookies, {
      allowRefresh: true,
    });
    expect(session.accessToken).toBe("at_fresh");
    expect(cookies.get(SESSION_COOKIE)?.value).toBe("at_fresh");
    expect(cookies.get(REFRESH_COOKIE)?.value).toBe("rt_rotated");
    expect(cookies.get(ORG_SCOPE_COOKIE)?.value).toBe("org_a");
  });

  it("throws tenant scope mismatch when expected org differs", async () => {
    const cookies = new MemoryCookies();
    writeSessionCookies(cookies, {
      accessToken: "at_good",
      refreshToken: "rt_good",
      identity: {
        org_id: "org_a",
        node_id: "node_operator",
        subject: "ava",
      },
    });

    const client = createSessionClient();
    await expect(
      requireSession(client, cookies, {
        allowRefresh: false,
        expectedOrgId: "org_b",
      }),
    ).rejects.toBeInstanceOf(TenantScopeError);
  });
});

function createSessionClient(): ControlApiClient {
  return {
    contractVersion: "api-v1",
    async loginStart() {
      return {
        login_url: "https://issuer.test/login",
        state: "state_1",
        expires_at: "2026-03-01T00:00:00Z",
      };
    },
    async loginExchange() {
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
          message: "refresh invalid",
        });
      }
      return {
        access_token: "at_fresh",
        refresh_token: "rt_rotated",
        expires_in_seconds: 900,
      };
    },
    async validateSession(accessToken: string) {
      if (accessToken === "at_expired") {
        throw new ControlApiError({
          code: "AUTH_EXPIRED_TOKEN",
          retry: "NEVER",
          op: "auth.validate",
          status: 401,
          message: "token expired",
        });
      }
      if (accessToken !== "at_good" && accessToken !== "at_fresh") {
        throw new ControlApiError({
          code: "AUTH_INVALID_TOKEN",
          retry: "NEVER",
          op: "auth.validate",
          status: 401,
          message: "token invalid",
        });
      }
      return {
        identity: {
          org_id: "org_a",
          node_id: "node_operator",
          subject: "ava",
        },
      };
    },
    async createNetwork() {
      throw new Error("not implemented");
    },
    async enrollNode() {
      throw new Error("not implemented");
    },
    async listPolicies() {
      throw new Error("not implemented");
    },
    async upsertPolicy() {
      throw new Error("not implemented");
    },
    async listActivePorts() {
      throw new Error("not implemented");
    },
    async listAuditEvents() {
      throw new Error("not implemented");
    },
    async readSubscriptionBatch() {
      throw new Error("not implemented");
    },
    async revokeNode() {
      throw new Error("not implemented");
    },
  };
}

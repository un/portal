import type { ActivePort, AuditEvent, EnrollmentBundle, Network, Policy, PolicyAction } from "@/lib/control-api";
import { redactSensitiveText } from "@/lib/redaction";

export class WebSurfaceError extends Error {
  readonly status: number;

  constructor(message: string, status: number) {
    super(message);
    this.status = status;
    this.name = "WebSurfaceError";
  }
}

type SurfaceClientOptions = {
  fetchImpl?: typeof fetch;
  basePath?: string;
};

export function createWebSurfaceClient(options: SurfaceClientOptions = {}) {
  const fetchImpl = options.fetchImpl ?? fetch;
  const basePath = options.basePath ?? "/api/web";

  async function request<T>(path: string, init: RequestInit): Promise<T> {
    const response = await fetchImpl(`${basePath}${path}`, {
      ...init,
      headers: {
        "Content-Type": "application/json; charset=utf-8",
        ...(init.headers ?? {}),
      },
    });
    if (!response.ok) {
      let message = `${path} failed`;
      try {
        const body = (await response.json()) as { error?: string };
        if (typeof body.error === "string" && body.error.trim() !== "") {
          message = redactSensitiveText(body.error);
        }
      } catch {
        message = `${path} failed with status ${response.status}`;
      }
      throw new WebSurfaceError(message, response.status);
    }
    return (await response.json()) as T;
  }

  return {
    createNetwork(input: { name: string; cidr: string }) {
      return request<{ network: Network }>("/onboarding/network", {
        method: "POST",
        body: JSON.stringify(input),
      });
    },

    enrollNode(input: { network_id: string; display_name: string }) {
      return request<{ bundle: EnrollmentBundle }>("/onboarding/node", {
        method: "POST",
        body: JSON.stringify(input),
      });
    },

    listPolicies(networkId: string) {
      const query = new URLSearchParams({ network_id: networkId });
      return request<{ items: Policy[] }>(`/policies?${query.toString()}`, {
        method: "GET",
      });
    },

    upsertPolicy(input: {
      network_id: string;
      server_node_id: string;
      remote_port: number;
      action: PolicyAction;
    }) {
      return request<{ policy: Policy }>("/policies", {
        method: "PUT",
        body: JSON.stringify(input),
      });
    },

    monitoring(input: {
      network_id: string;
      cursor?: string;
      node_id?: string;
    }) {
      const query = new URLSearchParams({ network_id: input.network_id });
      if (input.cursor) {
        query.set("cursor", input.cursor);
      }
      if (input.node_id) {
        query.set("node_id", input.node_id);
      }
      return request<{ items: ActivePort[]; cursor?: string; connected: boolean; disconnectedReason?: string }>(
        `/monitoring?${query.toString()}`,
        {
          method: "GET",
        },
      );
    },

    audit(input: {
      network_id?: string;
      cursor?: string;
      limit?: number;
    }) {
      const query = new URLSearchParams();
      if (input.network_id) {
        query.set("network_id", input.network_id);
      }
      if (input.cursor) {
        query.set("cursor", input.cursor);
      }
      if (input.limit) {
        query.set("limit", String(input.limit));
      }
      return request<{ items: AuditEvent[]; next_cursor?: string }>(`/audit?${query.toString()}`, {
        method: "GET",
      });
    },

    revokeNode(input: { node_id: string; reason: string; network_id: string }) {
      return request<{
        node_id: string;
        state: "pending" | "active" | "revoked";
        monitoring: { items: ActivePort[]; cursor?: string; connected: boolean; disconnectedReason?: string };
      }>("/revoke", {
        method: "POST",
        body: JSON.stringify(input),
      });
    },
  };
}

import {
  ControlApiError,
  decodeEventPayload,
  type ActivePort,
  type AuditEvent,
  type ControlApiClient,
  type EnrollmentBundle,
  type Network,
  type Policy,
  type PolicyAction,
  type SubscriptionEvent,
} from "@/lib/control-api";
import { type CookieStoreLike, TenantScopeError, requireSession, writeSessionCookies } from "@/lib/session";

type WorkflowDeps = {
  client: ControlApiClient;
  cookieStore: CookieStoreLike;
};

type MonitoringSnapshot = {
  items: ActivePort[];
  cursor?: string;
  connected: boolean;
  disconnectedReason?: string;
};

export async function loginOperator(
  deps: WorkflowDeps,
  input: {
    authCode: string;
    redirectUri: string;
  },
) {
  const started = await deps.client.loginStart("web-portal", input.redirectUri);
  const exchanged = await deps.client.loginExchange(started.state, input.authCode);
  const session = await deps.client.validateSession(exchanged.access_token);

  writeSessionCookies(deps.cookieStore, {
    accessToken: exchanged.access_token,
    refreshToken: exchanged.refresh_token,
    identity: session.identity,
    accessMaxAgeSeconds: exchanged.expires_in_seconds,
  });

  return {
    identity: session.identity,
    login_url: started.login_url,
    login_state: started.state,
  };
}

export async function createNetwork(deps: WorkflowDeps, input: { name: string; cidr: string }): Promise<Network> {
  const session = await requireSession(deps.client, deps.cookieStore, { allowRefresh: false });
  const response = await deps.client.createNetwork(session.accessToken, input);
  if (response.network.org_id !== session.identity.org_id) {
    throw new TenantScopeError("network write escaped tenant scope");
  }
  return response.network;
}

export async function enrollNode(
  deps: WorkflowDeps,
  input: {
    network_id: string;
    display_name: string;
  },
): Promise<EnrollmentBundle> {
  const session = await requireSession(deps.client, deps.cookieStore, { allowRefresh: false });
  const bundle = await deps.client.enrollNode(session.accessToken, input);
  if (bundle.node.org_id !== session.identity.org_id || bundle.node.network_id !== input.network_id) {
    throw new TenantScopeError("enrollment response escaped tenant scope");
  }
  return bundle;
}

export async function loadPolicies(deps: WorkflowDeps, networkId: string): Promise<Policy[]> {
  const session = await requireSession(deps.client, deps.cookieStore, { allowRefresh: false });
  const response = await deps.client.listPolicies(session.accessToken, networkId);
  return response.items.filter((item) => item.org_id === session.identity.org_id);
}

export function applyOptimisticPolicyUpdate(
  existing: Policy[],
  update: {
    network_id: string;
    server_node_id: string;
    remote_port: number;
    action: PolicyAction;
  },
  actor: string,
  now = new Date().toISOString(),
): {
  optimistic: Policy[];
  rollback: Policy[];
} {
  const rollback = existing.map((item) => ({ ...item }));
  const optimistic = existing.map((item) => ({ ...item }));
  const index = optimistic.findIndex((item) => policyKey(item) === policyKey(update));
  if (index >= 0) {
    optimistic[index] = {
      ...optimistic[index],
      action: update.action,
      updated_by: actor,
      updated_at: now,
    };
    return { optimistic, rollback };
  }

  optimistic.unshift({
    org_id: "pending",
    network_id: update.network_id,
    server_node_id: update.server_node_id,
    remote_port: update.remote_port,
    action: update.action,
    updated_by: actor,
    updated_at: now,
  });
  return { optimistic, rollback };
}

export async function savePolicy(
  deps: WorkflowDeps,
  update: {
    network_id: string;
    server_node_id: string;
    remote_port: number;
    action: PolicyAction;
  },
): Promise<Policy> {
  const session = await requireSession(deps.client, deps.cookieStore, { allowRefresh: false });
  const response = await deps.client.upsertPolicy(session.accessToken, update);
  if (response.policy.org_id !== session.identity.org_id) {
    throw new TenantScopeError("policy update escaped tenant scope");
  }
  return response.policy;
}

export async function loadMonitoringSnapshot(
  deps: WorkflowDeps,
  input: {
    network_id: string;
    node_id?: string;
    cursor?: string;
  },
): Promise<MonitoringSnapshot> {
  const session = await requireSession(deps.client, deps.cookieStore, { allowRefresh: false });
  const active = await deps.client.listActivePorts(session.accessToken, {
    network_id: input.network_id,
    node_id: input.node_id,
  });

  const scoped = active.items.filter((item) => item.key.org_id === session.identity.org_id);
  try {
    const events = await deps.client.readSubscriptionBatch(session.accessToken, {
      network_id: input.network_id,
      cursor: input.cursor,
    });
    const reduced = reduceActivePortEvents(scoped, events);
    return {
      items: reduced.items,
      cursor: reduced.cursor,
      connected: true,
    };
  } catch (error) {
    if (error instanceof ControlApiError && (error.code === "TIMEOUT" || error.code === "UNAVAILABLE")) {
      return {
        items: scoped,
        cursor: input.cursor,
        connected: false,
        disconnectedReason: error.message,
      };
    }
    throw error;
  }
}

export async function loadAuditFeed(
  deps: WorkflowDeps,
  input: {
    network_id?: string;
    cursor?: string;
    limit?: number;
  },
): Promise<{ items: AuditEvent[]; next_cursor?: string }> {
  const session = await requireSession(deps.client, deps.cookieStore, { allowRefresh: false });
  const response = await deps.client.listAuditEvents(session.accessToken, input);
  return {
    items: response.items.filter((item) => item.org_id === session.identity.org_id),
    next_cursor: response.next_cursor,
  };
}

export async function revokeNode(
  deps: WorkflowDeps,
  input: {
    node_id: string;
    reason: string;
    network_id: string;
  },
): Promise<{
  node_id: string;
  state: "pending" | "active" | "revoked";
  monitoring: MonitoringSnapshot;
}> {
  const session = await requireSession(deps.client, deps.cookieStore, { allowRefresh: false });
  const revoked = await deps.client.revokeNode(session.accessToken, input.node_id, input.reason);
  if (revoked.node.org_id !== session.identity.org_id) {
    throw new TenantScopeError("revoke response escaped tenant scope");
  }

  const monitoring = await loadMonitoringSnapshot(deps, {
    network_id: input.network_id,
    cursor: undefined,
  });

  return {
    node_id: revoked.node.id,
    state: revoked.node.state,
    monitoring,
  };
}

export function reduceActivePortEvents(existing: ActivePort[], events: SubscriptionEvent[]): { items: ActivePort[]; cursor?: string } {
  const records = new Map<string, ActivePort>();
  const versions = new Map<string, number>();
  for (const item of existing) {
    records.set(activePortKey(item), item);
    versions.set(activePortKey(item), Number.NEGATIVE_INFINITY);
  }

  let cursor: string | undefined;
  for (const event of events) {
    cursor = event.version;
    const version = parseVersion(event.version);
    if (event.topic === "active-port.upsert") {
      const payload = decodeEventPayload<ActivePort>(event);
      const key = activePortKey(payload);
      if (version <= (versions.get(key) ?? Number.NEGATIVE_INFINITY)) {
        continue;
      }
      versions.set(key, version);
      records.set(key, payload);
      continue;
    }

    if (event.topic === "active-port.delete") {
      const payload = decodeEventPayload<Pick<ActivePort, "key">>(event);
      const key = activePortKeyFromRoute(payload.key);
      if (version <= (versions.get(key) ?? Number.NEGATIVE_INFINITY)) {
        continue;
      }
      versions.set(key, version);
      records.delete(key);
      continue;
    }

    if (event.topic === "token.revoke" || event.topic === "policy.change") {
      for (const [key, value] of records.entries()) {
        if (version > (versions.get(key) ?? Number.NEGATIVE_INFINITY)) {
          versions.set(key, version);
        }
        records.set(key, {
          ...value,
          status: "draining",
        });
      }
    }
  }

  return {
    items: [...records.values()],
    cursor,
  };
}

function parseVersion(version: string): number {
  const value = Number.parseInt(version, 10);
  return Number.isFinite(value) ? value : Number.NEGATIVE_INFINITY;
}

function policyKey(input: Pick<Policy, "network_id" | "server_node_id" | "remote_port">): string {
  return `${input.network_id}:${input.server_node_id}:${input.remote_port}`;
}

function activePortKey(input: ActivePort): string {
  return activePortKeyFromRoute(input.key);
}

function activePortKeyFromRoute(key: ActivePort["key"]): string {
  return `${key.org_id}:${key.network_id}:${key.server_node_id}:${key.remote_port}`;
}

const API_CONTRACT_VERSION = "api-v1";

export type BackendErrorCode =
  | "AUTH_INVALID_TOKEN"
  | "AUTH_EXPIRED_TOKEN"
  | "POLICY_DENIED"
  | "ROUTE_NOT_FOUND"
  | "LEASE_EXPIRED"
  | "CONFLICT"
  | "RATE_LIMITED"
  | "TIMEOUT"
  | "UNAVAILABLE"
  | "INTERNAL"
  | "UNKNOWN";

export type BackendRetry = "NEVER" | "IMMEDIATE" | "BACKOFF";

export type Identity = {
  org_id: string;
  node_id: string;
  subject: string;
};

export type LoginStartResponse = {
  login_url: string;
  state: string;
  expires_at: string;
};

export type LoginExchangeResponse = {
  access_token: string;
  refresh_token: string;
  expires_in_seconds: number;
  issued_at?: string;
  access_expires_at?: string;
  refresh_expires_at?: string;
};

export type SessionResponse = {
  identity: Identity;
};

export type Network = {
  id: string;
  org_id: string;
  name: string;
  cidr: string;
  created_by: string;
  created_at: string;
};

export type CreateNetworkRequest = {
  name: string;
  cidr: string;
};

export type NodeState = "pending" | "active" | "revoked";

export type EnrolledNode = {
  id: string;
  org_id: string;
  network_id: string;
  display_name: string;
  state: NodeState;
  created_at: string;
};

export type EnrollNodeRequest = {
  network_id: string;
  display_name: string;
};

export type EnrollmentBundle = {
  node: EnrolledNode;
  bootstrap_token: string;
  cli_command: string;
};

export type PolicyAction = "allow" | "deny";

export type Policy = {
  org_id: string;
  network_id: string;
  server_node_id: string;
  remote_port: number;
  action: PolicyAction;
  updated_by: string;
  updated_at: string;
};

export type ActivePortStatus = "active" | "warm_idle" | "draining";

export type ActivePort = {
  key: {
    org_id: string;
    network_id: string;
    server_node_id: string;
    remote_port: number;
  };
  advertiser: string;
  lease_id: string;
  status: ActivePortStatus;
};

export type AuditEvent = {
  id: string;
  org_id: string;
  actor: string;
  action: string;
  target: string;
  detail: string;
  created_at: string;
  schema_version?: string;
  component?: string;
  topic?: string;
  outcome?: string;
  reason?: string;
  request_id?: string;
  tenant_hash?: string;
  network_id?: string;
  node_id?: string;
  remote_port?: string;
};

export type RevokeNodeResponse = {
  node: EnrolledNode;
};

export type SubscriptionTopic =
  | "active-port.upsert"
  | "active-port.delete"
  | "policy.change"
  | "token.revoke"
  | "lease.renew";

export type SubscriptionEvent = {
  topic: SubscriptionTopic;
  version: string;
  payload_base64: string;
};

type EnvelopeError = {
  code?: string;
  message?: string;
  retry?: string;
  op?: string;
  request_id?: string;
  details?: Record<string, unknown>;
};

export class ControlApiError extends Error {
  readonly code: BackendErrorCode;
  readonly retry: BackendRetry;
  readonly op: string;
  readonly status: number;
  readonly requestId?: string;
  readonly details?: Record<string, unknown>;

  constructor(input: {
    code: BackendErrorCode;
    retry: BackendRetry;
    op: string;
    status: number;
    message: string;
    requestId?: string;
    details?: Record<string, unknown>;
  }) {
    super(input.message);
    this.code = input.code;
    this.retry = input.retry;
    this.op = input.op;
    this.status = input.status;
    this.requestId = input.requestId;
    this.details = input.details;
    this.name = "ControlApiError";
  }
}

type RequestOptions = {
  method: "GET" | "POST" | "PUT";
  path: string;
  accessToken?: string;
  body?: unknown;
  expectedStatus?: number;
  accept?: string;
  responseType?: "json" | "text";
};

type ClientOptions = {
  baseUrl?: string;
  fetchImpl?: typeof fetch;
};

export type ControlApiClient = ReturnType<typeof createControlApiClient>;

export function createControlApiClient(options: ClientOptions = {}) {
  const baseUrl = normalizeBaseUrl(options.baseUrl ?? process.env.NEXT_PUBLIC_CONTROL_API_BASE_URL ?? "http://localhost:8080");
  const fetchImpl = options.fetchImpl ?? fetch;

  async function request<T>(input: RequestOptions): Promise<T> {
    const url = `${baseUrl}${input.path}`;
    const headers = new Headers();
    headers.set("Accept", input.accept ?? "application/json");
    headers.set("X-Portal-Api-Version", API_CONTRACT_VERSION);
    if (input.body !== undefined) {
      headers.set("Content-Type", "application/json; charset=utf-8");
    }
    if (input.accessToken) {
      headers.set("Authorization", `Bearer ${input.accessToken}`);
    }

    const response = await fetchImpl(url, {
      method: input.method,
      headers,
      body: input.body === undefined ? undefined : JSON.stringify(input.body),
      cache: "no-store",
    });

    const expectedStatus = input.expectedStatus ?? 200;
    if (response.status !== expectedStatus) {
      throw await buildControlApiError(response, input.path);
    }

    if (expectedStatus === 204) {
      return undefined as T;
    }

    if (input.responseType === "text") {
      return (await response.text()) as T;
    }

    try {
      return (await response.json()) as T;
    } catch (error) {
      throw new ControlApiError({
        code: "UNKNOWN",
        retry: "BACKOFF",
        op: input.path,
        status: response.status,
        message: `invalid JSON response for ${input.path}`,
        details: {
          cause: error instanceof Error ? error.message : String(error),
        },
      });
    }
  }

  return {
    contractVersion: API_CONTRACT_VERSION,

    loginStart(client = "web-portal", redirectUri = "http://localhost:3000/login/callback") {
      return request<LoginStartResponse>({
        method: "POST",
        path: "/v1/auth/login/start",
        body: {
          client,
          redirect_uri: redirectUri,
        },
      });
    },

    loginExchange(state: string, authCode: string) {
      return request<LoginExchangeResponse>({
        method: "POST",
        path: "/v1/auth/login/exchange",
        body: {
          state: state.trim(),
          auth_code: authCode.trim(),
        },
      });
    },

    refreshSession(refreshToken: string) {
      return request<LoginExchangeResponse>({
        method: "POST",
        path: "/v1/auth/session/refresh",
        body: {
          refresh_token: refreshToken.trim(),
        },
      });
    },

    validateSession(accessToken: string) {
      return request<SessionResponse>({
        method: "GET",
        path: "/v1/auth/session",
        accessToken,
      });
    },

    createNetwork(accessToken: string, payload: CreateNetworkRequest) {
      return request<{ network: Network }>({
        method: "POST",
        path: "/v1/networks",
        accessToken,
        body: {
          name: payload.name.trim(),
          cidr: payload.cidr.trim(),
        },
      });
    },

    enrollNode(accessToken: string, payload: EnrollNodeRequest) {
      return request<EnrollmentBundle>({
        method: "POST",
        path: `/v1/networks/${encodeURIComponent(payload.network_id)}/nodes/enroll`,
        accessToken,
        body: {
          display_name: payload.display_name.trim(),
        },
      });
    },

    listPolicies(accessToken: string, networkId: string) {
      const params = new URLSearchParams({ network_id: networkId.trim() });
      return request<{ items: Policy[] }>({
        method: "GET",
        path: `/v1/policies?${params.toString()}`,
        accessToken,
      });
    },

    upsertPolicy(
      accessToken: string,
      payload: {
        network_id: string;
        server_node_id: string;
        remote_port: number;
        action: PolicyAction;
      },
    ) {
      const path = `/v1/policies/${encodeURIComponent(payload.network_id)}/${encodeURIComponent(payload.server_node_id)}/${payload.remote_port}`;
      return request<{ policy: Policy }>({
        method: "PUT",
        path,
        accessToken,
        body: {
          action: payload.action,
        },
      });
    },

    listActivePorts(accessToken: string, payload: { network_id: string; node_id?: string }) {
      const params = new URLSearchParams({ network_id: payload.network_id.trim() });
      if (payload.node_id) {
        params.set("node_id", payload.node_id.trim());
      }
      return request<{ items: ActivePort[] }>({
        method: "GET",
        path: `/v1/active-ports?${params.toString()}`,
        accessToken,
      });
    },

    listAuditEvents(accessToken: string, payload: { network_id?: string; cursor?: string; limit?: number }) {
      const params = new URLSearchParams();
      if (payload.network_id) {
        params.set("network_id", payload.network_id.trim());
      }
      if (payload.cursor) {
        params.set("cursor", payload.cursor.trim());
      }
      if (payload.limit) {
        params.set("limit", String(payload.limit));
      }
      const query = params.toString();
      return request<{ items: AuditEvent[]; next_cursor?: string }>({
        method: "GET",
        path: query === "" ? "/v1/audit-events" : `/v1/audit-events?${query}`,
        accessToken,
      });
    },

    async readSubscriptionBatch(
      accessToken: string,
      payload: {
        network_id: string;
        cursor?: string;
      },
    ) {
      const params = new URLSearchParams({ network_id: payload.network_id.trim() });
      if (payload.cursor) {
        params.set("cursor", payload.cursor.trim());
      }
      const url = `${baseUrl}/v1/events/subscribe?${params.toString()}`;
      const headers = new Headers();
      headers.set("Accept", "text/event-stream");
      headers.set("X-Portal-Api-Version", API_CONTRACT_VERSION);
      headers.set("Authorization", `Bearer ${accessToken}`);

      const response = await fetchImpl(url, {
        method: "GET",
        headers,
        cache: "no-store",
      });
      if (response.status !== 200) {
        throw await buildControlApiError(response, "/v1/events/subscribe");
      }

      if (!response.body) {
        return [];
      }

      const reader = response.body.getReader();
      const decoder = new TextDecoder();
      const deadline = Date.now() + 1200;
      let raw = "";

      try {
        while (Date.now() < deadline) {
          const remaining = deadline - Date.now();
          const chunk = await readWithTimeout(reader, remaining);
          if (!chunk) {
            break;
          }
          if (chunk.done) {
            break;
          }
          raw += decoder.decode(chunk.value, { stream: true });
          if (parseEventStream(raw).length >= 25) {
            break;
          }
        }
      } finally {
        await reader.cancel();
      }

      return parseEventStream(raw);
    },

    revokeNode(accessToken: string, nodeId: string, reason: string) {
      return request<RevokeNodeResponse>({
        method: "POST",
        path: `/v1/nodes/${encodeURIComponent(nodeId)}/revoke`,
        accessToken,
        body: {
          reason: reason.trim(),
        },
      });
    },
  };
}

export function parseEventStream(raw: string): SubscriptionEvent[] {
  const events: SubscriptionEvent[] = [];
  for (const line of raw.split("\n")) {
    const trimmed = line.trim();
    if (!trimmed.startsWith("data:")) {
      continue;
    }
    const payload = trimmed.slice(5).trim();
    if (payload === "") {
      continue;
    }
    try {
      const parsed = JSON.parse(payload) as Partial<SubscriptionEvent>;
      if (
        isTopic(parsed.topic) &&
        typeof parsed.version === "string" &&
        parsed.version.trim() !== "" &&
        typeof parsed.payload_base64 === "string" &&
        parsed.payload_base64.trim() !== ""
      ) {
        events.push({
          topic: parsed.topic,
          version: parsed.version,
          payload_base64: parsed.payload_base64,
        });
      }
    } catch {
      continue;
    }
  }
  return events;
}

export function decodeEventPayload<T>(event: SubscriptionEvent): T {
  const base64 = event.payload_base64;
  let decoded = "";
  if (typeof atob === "function") {
    decoded = atob(base64);
  } else {
    decoded = Buffer.from(base64, "base64").toString("utf-8");
  }
  return JSON.parse(decoded) as T;
}

function normalizeBaseUrl(value: string): string {
  const base = value.trim();
  if (base === "") {
    throw new Error("NEXT_PUBLIC_CONTROL_API_BASE_URL is required");
  }
  try {
    const parsed = new URL(base);
    if (parsed.protocol !== "http:" && parsed.protocol !== "https:") {
      throw new Error("invalid protocol");
    }
    return parsed.origin + parsed.pathname.replace(/\/$/, "");
  } catch {
    throw new Error("NEXT_PUBLIC_CONTROL_API_BASE_URL must be a valid URL");
  }
}

function isTopic(value: unknown): value is SubscriptionTopic {
  return (
    value === "active-port.upsert" ||
    value === "active-port.delete" ||
    value === "policy.change" ||
    value === "token.revoke" ||
    value === "lease.renew"
  );
}

async function buildControlApiError(response: Response, op: string): Promise<ControlApiError> {
  let envelope: EnvelopeError | undefined;
  try {
    const body = (await response.json()) as { error?: EnvelopeError };
    envelope = body.error;
  } catch {
    envelope = undefined;
  }

  const code = parseCode(envelope?.code, response.status);
  const retry = parseRetry(envelope?.retry, code);
  const message =
    typeof envelope?.message === "string" && envelope.message.trim() !== ""
      ? envelope.message
      : `${op} failed with status ${response.status}`;

  return new ControlApiError({
    code,
    retry,
    op: envelope?.op?.trim() || op,
    status: response.status,
    message,
    requestId: envelope?.request_id,
    details: envelope?.details,
  });
}

function parseCode(value: string | undefined, status: number): BackendErrorCode {
  switch (value) {
    case "AUTH_INVALID_TOKEN":
    case "AUTH_EXPIRED_TOKEN":
    case "POLICY_DENIED":
    case "ROUTE_NOT_FOUND":
    case "LEASE_EXPIRED":
    case "CONFLICT":
    case "RATE_LIMITED":
    case "TIMEOUT":
    case "UNAVAILABLE":
    case "INTERNAL":
    case "UNKNOWN":
      return value;
    default:
      if (status === 401 || status === 403) {
        return "AUTH_INVALID_TOKEN";
      }
      if (status === 409) {
        return "CONFLICT";
      }
      if (status === 408) {
        return "TIMEOUT";
      }
      if (status >= 500) {
        return "UNAVAILABLE";
      }
      return "UNKNOWN";
  }
}

function parseRetry(value: string | undefined, code: BackendErrorCode): BackendRetry {
  if (value === "NEVER" || value === "IMMEDIATE" || value === "BACKOFF") {
    return value;
  }
  switch (code) {
    case "AUTH_INVALID_TOKEN":
    case "AUTH_EXPIRED_TOKEN":
    case "POLICY_DENIED":
    case "ROUTE_NOT_FOUND":
      return "NEVER";
    case "CONFLICT":
      return "IMMEDIATE";
    default:
      return "BACKOFF";
  }
}

async function readWithTimeout(
  reader: ReadableStreamDefaultReader<Uint8Array>,
  timeoutMs: number,
): Promise<ReadableStreamReadResult<Uint8Array> | undefined> {
  if (timeoutMs <= 0) {
    return undefined;
  }

  const timeoutToken = Symbol("timeout");
  const timed = await Promise.race([reader.read(), delay(timeoutMs, timeoutToken)]);
  if (timed === timeoutToken) {
    return undefined;
  }
  return timed as ReadableStreamReadResult<Uint8Array>;
}

function delay(timeoutMs: number, value: symbol): Promise<symbol> {
  return new Promise((resolve) => {
    setTimeout(() => resolve(value), timeoutMs);
  });
}

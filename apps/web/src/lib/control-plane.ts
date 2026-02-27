export type TenantUser = {
  id: string;
  orgId: string;
  email: string;
  password: string;
  name: string;
};

export type OperatorSession = {
  id: string;
  userId: string;
  orgId: string;
  createdAt: string;
};

export type Network = {
  id: string;
  orgId: string;
  name: string;
  cidr: string;
  createdBy: string;
  createdAt: string;
};

export type NodeRecord = {
  id: string;
  orgId: string;
  networkId: string;
  displayName: string;
  enrollmentToken: string;
  state: "pending" | "active" | "revoked";
  createdAt: string;
};

export type EnrollmentBundle = {
  node: NodeRecord;
  cliCommand: string;
};

export type PolicyAction = "allow" | "deny";

export type PolicyRule = {
  id: string;
  orgId: string;
  networkId: string;
  serverNodeId: string;
  remotePort: number;
  action: PolicyAction;
  updatedBy: string;
  updatedAt: string;
};

export type ActivePortStatus = "active" | "warm_idle" | "draining";

export type ActivePortRecord = {
  id: string;
  orgId: string;
  networkId: string;
  serverNodeId: string;
  remotePort: number;
  status: ActivePortStatus;
  leaseExpiresAt: string;
  updatedAt: string;
};

export type AuditEvent = {
  id: string;
  orgId: string;
  actor: string;
  action: string;
  target: string;
  detail: string;
  createdAt: string;
};

type AuthInput = {
  email: string;
  password: string;
};

type NetworkInput = {
  sessionId: string;
  name: string;
  cidr: string;
};

type EnrollNodeInput = {
  sessionId: string;
  networkId: string;
  displayName: string;
};

type PolicyInput = {
  sessionId: string;
  networkId: string;
  serverNodeId: string;
  remotePort: number;
  action: PolicyAction;
};

type ActivePortInput = {
  sessionId: string;
  networkId: string;
  serverNodeId: string;
  remotePort: number;
  status: ActivePortStatus;
  leaseExpiresAt: string;
};

type RevokeNodeInput = {
  sessionId: string;
  nodeId: string;
  reason: string;
};

type SeedState = {
  users: TenantUser[];
  sessions: OperatorSession[];
  networks: Network[];
  nodes: NodeRecord[];
  policies: PolicyRule[];
  activePorts: ActivePortRecord[];
  auditEvents: AuditEvent[];
};

function isoNow(): string {
  return new Date().toISOString();
}

function safeId(prefix: string, value: string): string {
  return `${prefix}_${value.toLowerCase().replace(/[^a-z0-9]+/g, "-").replace(/(^-|-$)/g, "")}`;
}

function assertOrgSession(state: SeedState, sessionId: string): OperatorSession {
  const session = state.sessions.find((candidate) => candidate.id === sessionId);
  if (!session) {
    throw new Error("session_not_found");
  }
  return session;
}

function appendAudit(state: SeedState, session: OperatorSession, action: string, target: string, detail: string) {
  state.auditEvents.unshift({
    id: safeId("audit", `${action}-${state.auditEvents.length + 1}`),
    orgId: session.orgId,
    actor: session.userId,
    action,
    target,
    detail,
    createdAt: isoNow(),
  });
}

function mappingKey(networkId: string, serverNodeId: string, remotePort: number): string {
  return `${networkId}:${serverNodeId}:${remotePort}`;
}

export function createControlPlaneStore(seed?: Partial<SeedState>) {
  const state: SeedState = {
    users:
      seed?.users ??
      [
        {
          id: "user_ava-operator",
          orgId: "org_tidy-planet",
          email: "ava@tidyplanet.test",
          password: "opencode-demo",
          name: "Ava Operator",
        },
      ],
    sessions: seed?.sessions ?? [],
    networks: seed?.networks ?? [],
    nodes: seed?.nodes ?? [],
    policies: seed?.policies ?? [],
    activePorts: seed?.activePorts ?? [],
    auditEvents: seed?.auditEvents ?? [],
  };

  function login(input: AuthInput): OperatorSession {
    const account = state.users.find((candidate) => candidate.email === input.email.trim().toLowerCase());
    if (!account || account.password !== input.password) {
      throw new Error("invalid_credentials");
    }
    const session: OperatorSession = {
      id: safeId("sess", `${account.id}-${state.sessions.length + 1}`),
      userId: account.id,
      orgId: account.orgId,
      createdAt: isoNow(),
    };
    state.sessions.push(session);
    return session;
  }

  function createNetwork(input: NetworkInput): Network {
    const session = assertOrgSession(state, input.sessionId);
    const network: Network = {
      id: safeId("net", `${input.name}-${state.networks.length + 1}`),
      orgId: session.orgId,
      name: input.name.trim(),
      cidr: input.cidr.trim(),
      createdBy: session.userId,
      createdAt: isoNow(),
    };
    state.networks.push(network);
    appendAudit(state, session, "network.created", network.id, `Created network ${network.name}`);
    return network;
  }

  function enrollNode(input: EnrollNodeInput): EnrollmentBundle {
    const session = assertOrgSession(state, input.sessionId);
    const network = state.networks.find((candidate) => candidate.id === input.networkId && candidate.orgId === session.orgId);
    if (!network) {
      throw new Error("network_not_found");
    }

    const node: NodeRecord = {
      id: safeId("node", `${input.displayName}-${state.nodes.length + 1}`),
      orgId: session.orgId,
      networkId: network.id,
      displayName: input.displayName.trim(),
      enrollmentToken: safeId("bootstrap", `${network.id}-${state.nodes.length + 1}`),
      state: "pending",
      createdAt: isoNow(),
    };

    state.nodes.push(node);
    appendAudit(state, session, "node.enrolled", node.id, `Issued enrollment for ${node.displayName}`);

    return {
      node,
      cliCommand: `remcode-agent enroll --network ${network.id} --token ${node.enrollmentToken}`,
    };
  }

  function upsertPolicy(input: PolicyInput): PolicyRule {
    const session = assertOrgSession(state, input.sessionId);
    const scopedNetwork = state.networks.find((candidate) => candidate.id === input.networkId && candidate.orgId === session.orgId);
    if (!scopedNetwork) {
      throw new Error("network_not_found");
    }

    const key = mappingKey(input.networkId, input.serverNodeId, input.remotePort);
    const existing = state.policies.find(
      (candidate) => candidate.orgId === session.orgId && mappingKey(candidate.networkId, candidate.serverNodeId, candidate.remotePort) === key,
    );

    if (existing) {
      existing.action = input.action;
      existing.updatedBy = session.userId;
      existing.updatedAt = isoNow();
      appendAudit(
        state,
        session,
        "policy.updated",
        existing.id,
        `Set ${existing.serverNodeId}:${existing.remotePort} to ${existing.action}`,
      );
      return existing;
    }

    const created: PolicyRule = {
      id: safeId("pol", `${input.serverNodeId}-${input.remotePort}`),
      orgId: session.orgId,
      networkId: input.networkId,
      serverNodeId: input.serverNodeId,
      remotePort: input.remotePort,
      action: input.action,
      updatedBy: session.userId,
      updatedAt: isoNow(),
    };

    state.policies.push(created);
    appendAudit(state, session, "policy.created", created.id, `Created policy for ${created.serverNodeId}:${created.remotePort}`);
    return created;
  }

  function reportActivePort(input: ActivePortInput): ActivePortRecord {
    const session = assertOrgSession(state, input.sessionId);
    const scopedNetwork = state.networks.find((candidate) => candidate.id === input.networkId && candidate.orgId === session.orgId);
    if (!scopedNetwork) {
      throw new Error("network_not_found");
    }

    const key = mappingKey(input.networkId, input.serverNodeId, input.remotePort);
    const existing = state.activePorts.find(
      (candidate) => candidate.orgId === session.orgId && mappingKey(candidate.networkId, candidate.serverNodeId, candidate.remotePort) === key,
    );

    if (existing) {
      existing.status = input.status;
      existing.leaseExpiresAt = input.leaseExpiresAt;
      existing.updatedAt = isoNow();
      return existing;
    }

    const created: ActivePortRecord = {
      id: safeId("active", `${input.serverNodeId}-${input.remotePort}`),
      orgId: session.orgId,
      networkId: input.networkId,
      serverNodeId: input.serverNodeId,
      remotePort: input.remotePort,
      status: input.status,
      leaseExpiresAt: input.leaseExpiresAt,
      updatedAt: isoNow(),
    };
    state.activePorts.push(created);
    return created;
  }

  function listPolicies(sessionId: string): PolicyRule[] {
    const session = assertOrgSession(state, sessionId);
    return state.policies.filter((candidate) => candidate.orgId === session.orgId);
  }

  function listActivePorts(sessionId: string): ActivePortRecord[] {
    const session = assertOrgSession(state, sessionId);
    return state.activePorts.filter((candidate) => candidate.orgId === session.orgId);
  }

  function listAuditEvents(sessionId: string): AuditEvent[] {
    const session = assertOrgSession(state, sessionId);
    return state.auditEvents.filter((candidate) => candidate.orgId === session.orgId);
  }

  function revokeNode(input: RevokeNodeInput): NodeRecord {
    const session = assertOrgSession(state, input.sessionId);
    const node = state.nodes.find((candidate) => candidate.id === input.nodeId && candidate.orgId === session.orgId);
    if (!node) {
      throw new Error("node_not_found");
    }

    node.state = "revoked";
    state.activePorts
      .filter((candidate) => candidate.orgId === session.orgId && candidate.serverNodeId === node.id)
      .forEach((candidate) => {
        candidate.status = "draining";
        candidate.updatedAt = isoNow();
      });

    appendAudit(state, session, "node.revoked", node.id, `Revoked ${node.displayName}: ${input.reason}`);

    return node;
  }

  return {
    login,
    createNetwork,
    enrollNode,
    upsertPolicy,
    reportActivePort,
    listPolicies,
    listActivePorts,
    listAuditEvents,
    revokeNode,
    snapshot() {
      return {
        users: [...state.users],
        sessions: [...state.sessions],
        networks: [...state.networks],
        nodes: [...state.nodes],
        policies: [...state.policies],
        activePorts: [...state.activePorts],
        auditEvents: [...state.auditEvents],
      };
    },
  };
}

export function buildOnboardingPreview() {
  const store = createControlPlaneStore();
  const session = store.login({ email: "ava@tidyplanet.test", password: "opencode-demo" });
  const network = store.createNetwork({
    sessionId: session.id,
    name: "Payments Core",
    cidr: "10.24.0.0/24",
  });
  const enrollment = store.enrollNode({
    sessionId: session.id,
    networkId: network.id,
    displayName: "orders-api-sfo-1",
  });

  return {
    session,
    network,
    enrollment,
  };
}

export function buildPolicyMonitoringPreview() {
  const store = createControlPlaneStore();
  const session = store.login({ email: "ava@tidyplanet.test", password: "opencode-demo" });
  const network = store.createNetwork({
    sessionId: session.id,
    name: "Payments Core",
    cidr: "10.24.0.0/24",
  });
  const enrollment = store.enrollNode({
    sessionId: session.id,
    networkId: network.id,
    displayName: "orders-api-sfo-1",
  });

  const onboarding = {
    session,
    network,
    enrollment,
  };

  const policy = store.upsertPolicy({
    sessionId: onboarding.session.id,
    networkId: onboarding.network.id,
    serverNodeId: onboarding.enrollment.node.id,
    remotePort: 5432,
    action: "allow",
  });
  const activePort = store.reportActivePort({
    sessionId: onboarding.session.id,
    networkId: onboarding.network.id,
    serverNodeId: onboarding.enrollment.node.id,
    remotePort: 5432,
    status: "active",
    leaseExpiresAt: new Date(Date.now() + 5 * 60 * 1000).toISOString(),
  });

  return {
    onboarding,
    policy,
    activePort,
    audits: store.listAuditEvents(onboarding.session.id),
  };
}

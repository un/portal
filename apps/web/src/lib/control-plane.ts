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
  state: "pending" | "active";
  createdAt: string;
};

export type EnrollmentBundle = {
  node: NodeRecord;
  cliCommand: string;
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

type SeedState = {
  users: TenantUser[];
  sessions: OperatorSession[];
  networks: Network[];
  nodes: NodeRecord[];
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

    return {
      node,
      cliCommand: `remcode-agent enroll --network ${network.id} --token ${node.enrollmentToken}`,
    };
  }

  return {
    login,
    createNetwork,
    enrollNode,
    snapshot() {
      return {
        users: [...state.users],
        sessions: [...state.sessions],
        networks: [...state.networks],
        nodes: [...state.nodes],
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

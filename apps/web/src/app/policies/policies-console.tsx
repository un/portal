"use client";

import { useEffect, useMemo, useState } from "react";

import type { Policy, PolicyAction } from "@/lib/control-api";
import { WebSurfaceError, createWebSurfaceClient } from "@/lib/web-surface-client";

type PoliciesConsoleProps = {
  networkId: string;
};

export function PoliciesConsole({ networkId }: PoliciesConsoleProps) {
  const client = useMemo(() => createWebSurfaceClient(), []);
  const [policies, setPolicies] = useState<Policy[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [conflict, setConflict] = useState("");

  useEffect(() => {
    let mounted = true;
    setLoading(true);
    setError("");
    client
      .listPolicies(networkId)
      .then((response) => {
        if (!mounted) {
          return;
        }
        setPolicies(response.items);
      })
      .catch((requestError) => {
        if (!mounted) {
          return;
        }
        setError(formatSurfaceError(requestError));
      })
      .finally(() => {
        if (!mounted) {
          return;
        }
        setLoading(false);
      });

    return () => {
      mounted = false;
    };
  }, [client, networkId]);

  async function handleSubmit(formData: FormData) {
    setConflict("");
    const serverNodeId = String(formData.get("server_node_id") ?? "").trim();
    const remotePort = Number.parseInt(String(formData.get("remote_port") ?? ""), 10);
    const action = String(formData.get("action") ?? "") as PolicyAction;

    const rollback = policies;
    const optimistic = applyOptimistic(
      policies,
      {
        network_id: networkId,
        server_node_id: serverNodeId,
        remote_port: remotePort,
        action,
      },
      "operator",
    );
    setPolicies(optimistic);

    try {
      const response = await client.upsertPolicy({
        network_id: networkId,
        server_node_id: serverNodeId,
        remote_port: remotePort,
        action,
      });
      setPolicies((current) => {
        const withoutTarget = current.filter(
          (item) => `${item.network_id}:${item.server_node_id}:${item.remote_port}` !== policyKey(response.policy),
        );
        return [response.policy, ...withoutTarget];
      });
    } catch (requestError) {
      setPolicies(rollback);
      const message = formatSurfaceError(requestError);
      setConflict(message);
    }
  }

  return (
    <section className="cards">
      <article className="card">
        <h2>Live policy editor</h2>
        <p className="tiny muted">
          Editing applies optimistic updates immediately and rolls back if backend update fails.
        </p>
        <form action={handleSubmit} className="stacked-form">
          <label htmlFor="policy_server_node">Server node ID</label>
          <input id="policy_server_node" name="server_node_id" type="text" placeholder="node_orders_api" required />

          <label htmlFor="policy_remote_port">Remote port</label>
          <input id="policy_remote_port" name="remote_port" type="number" min={1} max={65535} placeholder="443" required />

          <label htmlFor="policy_action">Action</label>
          <select id="policy_action" name="action" defaultValue="allow">
            <option value="allow">allow</option>
            <option value="deny">deny</option>
          </select>

          <button className="action-link" type="submit">
            Save policy
          </button>
        </form>
        {conflict ? <p className="tiny error">Update failed: {conflict}</p> : null}
      </article>

      <article className="card">
        <h2>Current policies</h2>
        {loading ? <p className="tiny muted">Loading policies...</p> : null}
        {error ? <p className="tiny error">{error}</p> : null}
        {!loading && !error ? (
          <ul className="meta-list tiny">
            {policies.length === 0 ? <li>No policies</li> : null}
            {policies.map((policy) => (
              <li key={policyKey(policy)}>
                <code>{policy.server_node_id}</code>:<code>{policy.remote_port}</code> - <code>{policy.action}</code>
              </li>
            ))}
          </ul>
        ) : null}
      </article>
    </section>
  );
}

function policyKey(policy: Pick<Policy, "network_id" | "server_node_id" | "remote_port">): string {
  return `${policy.network_id}:${policy.server_node_id}:${policy.remote_port}`;
}

function applyOptimistic(
  existing: Policy[],
  update: {
    network_id: string;
    server_node_id: string;
    remote_port: number;
    action: PolicyAction;
  },
  actor: string,
): Policy[] {
  const current = existing.map((item) => ({ ...item }));
  const index = current.findIndex((item) => policyKey(item) === policyKey(update));
  const now = new Date().toISOString();
  if (index >= 0) {
    current[index] = {
      ...current[index],
      action: update.action,
      updated_by: actor,
      updated_at: now,
    };
    return current;
  }
  return [
    {
      org_id: "pending",
      network_id: update.network_id,
      server_node_id: update.server_node_id,
      remote_port: update.remote_port,
      action: update.action,
      updated_by: actor,
      updated_at: now,
    },
    ...current,
  ];
}

function formatSurfaceError(error: unknown): string {
  if (error instanceof WebSurfaceError) {
    return error.message;
  }
  if (error instanceof Error) {
    return error.message;
  }
  return "unexpected error";
}

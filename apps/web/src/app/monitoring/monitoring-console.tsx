"use client";

import { useEffect, useMemo, useRef, useState } from "react";

import type { ActivePort, AuditEvent } from "@/lib/control-api";
import { WebSurfaceError, createWebSurfaceClient } from "@/lib/web-surface-client";

type MonitoringConsoleProps = {
  networkId: string;
};

export function MonitoringConsole({ networkId }: MonitoringConsoleProps) {
  const client = useMemo(() => createWebSurfaceClient(), []);
  const [ports, setPorts] = useState<ActivePort[]>([]);
  const [audits, setAudits] = useState<AuditEvent[]>([]);
  const cursorRef = useRef<string | undefined>(undefined);
  const [connected, setConnected] = useState(true);
  const [error, setError] = useState("");
  const [revokeError, setRevokeError] = useState("");

  useEffect(() => {
    let active = true;
    cursorRef.current = undefined;

    async function refresh() {
      try {
        const [monitoring, audit] = await Promise.all([
          client.monitoring({
            network_id: networkId,
            cursor: cursorRef.current,
          }),
          client.audit({
            network_id: networkId,
            limit: 20,
          }),
        ]);
        if (!active) {
          return;
        }
        setPorts(monitoring.items);
        cursorRef.current = monitoring.cursor;
        setConnected(monitoring.connected);
        setAudits(audit.items);
        setError(monitoring.connected ? "" : monitoring.disconnectedReason ?? "subscription disconnected");
      } catch (requestError) {
        if (!active) {
          return;
        }
        setError(formatSurfaceError(requestError));
      }
    }

    void refresh();
    const timer = setInterval(() => {
      void refresh();
    }, 5000);

    return () => {
      active = false;
      clearInterval(timer);
    };
  }, [client, networkId]);

  async function handleRevoke(formData: FormData) {
    setRevokeError("");
    const nodeId = String(formData.get("node_id") ?? "").trim();
    const reason = String(formData.get("reason") ?? "").trim();
    try {
      const response = await client.revokeNode({
        node_id: nodeId,
        reason,
        network_id: networkId,
      });
      setPorts(response.monitoring.items);
      cursorRef.current = response.monitoring.cursor;
      setConnected(response.monitoring.connected);
      const audit = await client.audit({
        network_id: networkId,
        limit: 20,
      });
      setAudits(audit.items);
    } catch (requestError) {
      setRevokeError(formatSurfaceError(requestError));
    }
  }

  return (
    <section className="cards">
      <article className="card">
        <h2>Active ports</h2>
        <p className="tiny muted">
          Subscription state: <code>{connected ? "connected" : "disconnected"}</code>
        </p>
        {error ? <p className="tiny error">{error}</p> : null}
        <ul className="meta-list tiny">
          {ports.length === 0 ? <li>No active ports for this network</li> : null}
          {ports.map((port) => (
            <li key={portKey(port)}>
              <code>{port.key.server_node_id}</code>:<code>{port.key.remote_port}</code> - <code>{port.status}</code>
            </li>
          ))}
        </ul>
      </article>

      <article className="card">
        <h2>Revoke node</h2>
        <form action={handleRevoke} className="stacked-form">
          <label htmlFor="revoke_node_id">Node ID</label>
          <input id="revoke_node_id" name="node_id" type="text" placeholder="node_orders_api" required />

          <label htmlFor="revoke_reason">Reason</label>
          <input id="revoke_reason" name="reason" type="text" placeholder="credential rotation" required />

          <button className="action-link" type="submit">
            Revoke access
          </button>
        </form>
        {revokeError ? <p className="tiny error">{revokeError}</p> : null}
      </article>

      <article className="card">
        <h2>Audit feed</h2>
        <ul className="meta-list tiny">
          {audits.length === 0 ? <li>No audit events</li> : null}
          {audits.slice(0, 10).map((event) => (
            <li key={event.id}>
              <code>{event.action}</code> - {event.detail}
            </li>
          ))}
        </ul>
      </article>
    </section>
  );
}

function portKey(port: ActivePort): string {
  return `${port.key.org_id}:${port.key.network_id}:${port.key.server_node_id}:${port.key.remote_port}`;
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

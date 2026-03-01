"use client";

import { useMemo, useState } from "react";

import type { EnrollmentBundle, Network } from "@/lib/control-api";
import { WebSurfaceError, createWebSurfaceClient } from "@/lib/web-surface-client";

export function OnboardingConsole() {
  const client = useMemo(() => createWebSurfaceClient(), []);

  const [network, setNetwork] = useState<Network | null>(null);
  const [networkError, setNetworkError] = useState<string>("");

  const [enrollment, setEnrollment] = useState<EnrollmentBundle | null>(null);
  const [enrollmentError, setEnrollmentError] = useState<string>("");

  async function createNetworkAction(formData: FormData) {
    setNetworkError("");
    const name = String(formData.get("name") ?? "").trim();
    const cidr = String(formData.get("cidr") ?? "").trim();
    try {
      const response = await client.createNetwork({ name, cidr });
      setNetwork(response.network);
    } catch (error) {
      setNetworkError(formatSurfaceError(error));
    }
  }

  async function enrollNodeAction(formData: FormData) {
    setEnrollmentError("");
    const networkId = String(formData.get("network_id") ?? "").trim();
    const displayName = String(formData.get("display_name") ?? "").trim();
    try {
      const response = await client.enrollNode({
        network_id: networkId,
        display_name: displayName,
      });
      setEnrollment(response.bundle);
    } catch (error) {
      setEnrollmentError(formatSurfaceError(error));
    }
  }

  return (
    <section className="cards">
      <article className="card">
        <h2>Create network</h2>
        <form action={createNetworkAction} className="stacked-form">
          <label htmlFor="network_name">Network name</label>
          <input id="network_name" name="name" type="text" placeholder="Payments Core" required />

          <label htmlFor="network_cidr">CIDR</label>
          <input id="network_cidr" name="cidr" type="text" placeholder="10.24.0.0/24" required />

          <button className="action-link" type="submit">
            Create network
          </button>
        </form>
        {network ? (
          <p className="tiny">
            Created <code>{network.id}</code> for <code>{network.org_id}</code>.
          </p>
        ) : null}
        {networkError ? <p className="tiny error">{networkError}</p> : null}
      </article>

      <article className="card">
        <h2>Enroll node</h2>
        <form action={enrollNodeAction} className="stacked-form">
          <label htmlFor="node_network_id">Network ID</label>
          <input id="node_network_id" name="network_id" type="text" defaultValue={network?.id ?? ""} required />

          <label htmlFor="node_display_name">Node display name</label>
          <input id="node_display_name" name="display_name" type="text" placeholder="orders-api-sfo-1" required />

          <button className="action-link" type="submit">
            Issue enrollment
          </button>
        </form>
        {enrollment ? (
          <ul className="meta-list tiny">
            <li>
              Node: <code>{enrollment.node.id}</code>
            </li>
            <li>
              Bootstrap token: <code>{enrollment.bootstrap_token}</code>
            </li>
            <li>
              CLI command: <code>{enrollment.cli_command}</code>
            </li>
          </ul>
        ) : null}
        {enrollmentError ? <p className="tiny error">{enrollmentError}</p> : null}
      </article>
    </section>
  );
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

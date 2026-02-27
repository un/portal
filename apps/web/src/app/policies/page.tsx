import { buildPolicyMonitoringPreview } from "@/lib/control-plane";

export default function PoliciesPage() {
  const preview = buildPolicyMonitoringPreview();

  return (
    <main className="page-shell">
      <section className="hero">
        <span className="pill">Policy controls</span>
        <h1>Policy Editing</h1>
        <p className="muted">Operator updates are persisted per mapping key and immediately reflected in monitoring state.</p>
      </section>

      <section className="cards">
        <article className="card">
          <h2>Current rule</h2>
          <ul className="meta-list tiny">
            <li>
              Network: <code>{preview.policy.networkId}</code>
            </li>
            <li>
              Target: <code>{preview.policy.serverNodeId}</code>
            </li>
            <li>
              Remote port: <code>{preview.policy.remotePort}</code>
            </li>
            <li>
              Action: <code>{preview.policy.action}</code>
            </li>
          </ul>
        </article>

        <article className="card">
          <h2>Audit trace</h2>
          <p className="tiny">Latest event: {preview.audits[0]?.detail ?? "No events"}</p>
        </article>
      </section>
    </main>
  );
}

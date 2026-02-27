import { buildPolicyMonitoringPreview } from "@/lib/control-plane";

export default function MonitoringPage() {
  const preview = buildPolicyMonitoringPreview();

  return (
    <main className="page-shell">
      <section className="hero">
        <span className="pill">Monitoring</span>
        <h1>Active Ports and Audit Events</h1>
        <p className="muted">Visibility surface for current active mappings and most recent control actions.</p>
      </section>

      <section className="cards">
        <article className="card">
          <h2>Active port</h2>
          <ul className="meta-list tiny">
            <li>
              Node: <code>{preview.activePort.serverNodeId}</code>
            </li>
            <li>
              Port: <code>{preview.activePort.remotePort}</code>
            </li>
            <li>
              Status: <code>{preview.activePort.status}</code>
            </li>
            <li>
              Lease expiry: <code>{preview.activePort.leaseExpiresAt}</code>
            </li>
          </ul>
        </article>

        <article className="card">
          <h2>Recent audit events</h2>
          <ul className="meta-list tiny">
            {preview.audits.slice(0, 3).map((event) => (
              <li key={event.id}>
                <code>{event.action}</code> - {event.detail}
              </li>
            ))}
          </ul>
        </article>
      </section>
    </main>
  );
}

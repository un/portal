import { buildOnboardingPreview } from "@/lib/control-plane";

export default function OnboardingPage() {
  const preview = buildOnboardingPreview();

  return (
    <main className="page-shell">
      <section className="hero">
        <span className="pill">Step 2-3</span>
        <h1>Network and Node Onboarding</h1>
        <p className="muted">Create the network state, then mint a bootstrap token for first-time node enrollment.</p>
      </section>

      <section className="flow-grid" aria-label="Onboarding sequence">
        <article className="step">
          <h2 className="step-title">Network created</h2>
          <p className="tiny">
            <code>{preview.network.name}</code> with CIDR <code>{preview.network.cidr}</code> is now owned by
            <code> {preview.network.orgId}</code>.
          </p>
        </article>

        <article className="step">
          <h2 className="step-title">Node enrollment bundle</h2>
          <p className="tiny">
            Node <code>{preview.enrollment.node.displayName}</code> received bootstrap token
            <code> {preview.enrollment.node.enrollmentToken}</code>.
          </p>
        </article>

        <article className="step">
          <h2 className="step-title">CLI handoff</h2>
          <p className="tiny">
            Copy this command into the server host: <code>{preview.enrollment.cliCommand}</code>
          </p>
        </article>
      </section>
    </main>
  );
}

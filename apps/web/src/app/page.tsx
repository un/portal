import { scopeSummary } from "@/lib/scope";

export default function HomePage() {
  return (
    <main className="page-shell">
      <section className="hero">
        <span className="pill">Operator Surface</span>
        <h1>Tidy Planet Control Panel</h1>
        <p>{scopeSummary()}</p>
        <div className="inline-actions">
          <a className="action-link" href="/login">
            Login flow
          </a>
          <a className="action-link" href="/onboarding">
            Onboarding flow
          </a>
          <a className="action-link" href="/policies">
            Policy page
          </a>
          <a className="action-link" href="/monitoring">
            Monitoring page
          </a>
        </div>
      </section>

      <section className="cards" aria-label="Core flows">
        <article className="card">
          <h2>Auth</h2>
          <p className="tiny">Org-scoped sign-in for operators before any network or policy action.</p>
        </article>
        <article className="card">
          <h2>Network setup</h2>
          <p className="tiny">Create the tenant network record that powers mapping and policy ownership.</p>
        </article>
        <article className="card">
          <h2>Node enrollment</h2>
          <p className="tiny">Issue bootstrap token and copy the CLI enroll command for runtime nodes.</p>
        </article>
      </section>
    </main>
  );
}

import { createControlPlaneStore } from "@/lib/control-plane";

const demoEmail = "ava@tidyplanet.test";
const demoPassword = "opencode-demo";

export default function LoginPage() {
  const store = createControlPlaneStore();
  const session = store.login({ email: demoEmail, password: demoPassword });

  return (
    <main className="page-shell">
      <section className="hero">
        <span className="pill">Step 1</span>
        <h1>Operator Login</h1>
        <p className="muted">This flow validates credentials and issues an org-scoped operator session.</p>
      </section>

      <section className="cards">
        <article className="card">
          <h2>Demo credentials</h2>
          <ul className="meta-list tiny">
            <li>
              Email: <code>{demoEmail}</code>
            </li>
            <li>
              Password: <code>{demoPassword}</code>
            </li>
          </ul>
        </article>

        <article className="card">
          <h2>Issued session</h2>
          <ul className="meta-list tiny">
            <li>
              Session ID: <code>{session.id}</code>
            </li>
            <li>
              Org ID: <code>{session.orgId}</code>
            </li>
          </ul>
        </article>
      </section>
    </main>
  );
}

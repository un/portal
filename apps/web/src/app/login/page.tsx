import { cookies } from "next/headers";

import { loginWithAuthCodeAction, logoutAction } from "@/app/login/actions";
import { ORG_SCOPE_COOKIE, SESSION_COOKIE } from "@/lib/session";

type LoginPageProps = {
  searchParams?: Promise<Record<string, string | string[] | undefined>> | Record<string, string | string[] | undefined>;
};

export default async function LoginPage(props: LoginPageProps) {
  const searchParams = await resolveSearchParams(props.searchParams);
  const cookieStore = await cookies();
  const isLoggedIn = Boolean(cookieStore.get(SESSION_COOKIE)?.value);
  const orgScope = cookieStore.get(ORG_SCOPE_COOKIE)?.value ?? "";

  const nextPath = firstParam(searchParams.next) ?? "/onboarding";
  const error = firstParam(searchParams.error);
  const loggedOut = firstParam(searchParams.logged_out) === "1";

  return (
    <main className="page-shell">
      <section className="hero">
        <span className="pill">Step 1</span>
        <h1>Operator Login</h1>
        <p className="muted">This flow exchanges backend auth code for a scoped operator session cookie.</p>
      </section>

      <section className="cards">
        <article className="card">
          <h2>Login exchange</h2>
          <p className="tiny muted">Paste the auth code from your identity provider callback to establish session.</p>
          <form action={loginWithAuthCodeAction}>
            <input type="hidden" name="next" value={nextPath} />
            <label className="tiny" htmlFor="auth_code">
              Auth code
            </label>
            <input id="auth_code" name="auth_code" type="text" placeholder="code_..." autoComplete="off" required />
            <button className="action-link" type="submit">
              Exchange and login
            </button>
          </form>
          {error ? <p className="tiny error">Login failed: {formatError(error)}</p> : null}
          {loggedOut ? <p className="tiny muted">Session cleared.</p> : null}
        </article>

        <article className="card">
          <h2>Session scope</h2>
          <ul className="meta-list tiny">
            <li>
              Logged in: <code>{isLoggedIn ? "yes" : "no"}</code>
            </li>
            <li>
              Org scope: <code>{orgScope || "none"}</code>
            </li>
          </ul>
          {isLoggedIn ? (
            <form action={logoutAction}>
              <button className="action-link" type="submit">
                Logout
              </button>
            </form>
          ) : null}
        </article>
      </section>
    </main>
  );
}

async function resolveSearchParams(
  value: LoginPageProps["searchParams"],
): Promise<Record<string, string | string[] | undefined>> {
  if (!value) {
    return {};
  }
  return value instanceof Promise ? await value : value;
}

function firstParam(value: string | string[] | undefined): string | undefined {
  if (typeof value === "string") {
    return value;
  }
  if (Array.isArray(value)) {
    return value[0];
  }
  return undefined;
}

function formatError(code: string): string {
  switch (code) {
    case "auth_invalid_token":
      return "invalid or expired auth code";
    case "auth-code-required":
      return "auth code is required";
    default:
      return code;
  }
}

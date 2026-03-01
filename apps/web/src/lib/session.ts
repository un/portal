import { ControlApiError, type ControlApiClient, type Identity } from "@/lib/control-api";

export const SESSION_COOKIE = "portal_session";
export const REFRESH_COOKIE = "portal_refresh";
export const ORG_SCOPE_COOKIE = "portal_org";

type SessionCookieOptions = {
  httpOnly: boolean;
  secure: boolean;
  sameSite: "lax" | "strict";
  path: string;
  maxAge: number;
};

export type CookieStoreLike = {
  get(name: string): { value: string } | undefined;
  set?: (name: string, value: string, options: SessionCookieOptions) => void;
  delete?: (name: string) => void;
};

export type SessionContext = {
  accessToken: string;
  identity: Identity;
};

export class AuthRequiredError extends Error {
  constructor(message = "login required") {
    super(message);
    this.name = "AuthRequiredError";
  }
}

export class TenantScopeError extends Error {
  constructor(message = "tenant scope mismatch") {
    super(message);
    this.name = "TenantScopeError";
  }
}

export function readSessionTokens(cookieStore: Pick<CookieStoreLike, "get">): {
  accessToken?: string;
  refreshToken?: string;
  orgScope?: string;
} {
  const accessToken = cookieStore.get(SESSION_COOKIE)?.value?.trim();
  const refreshToken = cookieStore.get(REFRESH_COOKIE)?.value?.trim();
  const orgScope = cookieStore.get(ORG_SCOPE_COOKIE)?.value?.trim();
  return {
    accessToken: accessToken === "" ? undefined : accessToken,
    refreshToken: refreshToken === "" ? undefined : refreshToken,
    orgScope: orgScope === "" ? undefined : orgScope,
  };
}

export function writeSessionCookies(
  cookieStore: CookieStoreLike,
  input: {
    accessToken: string;
    refreshToken: string;
    identity: Identity;
    accessMaxAgeSeconds?: number;
    refreshMaxAgeSeconds?: number;
  },
) {
  if (!cookieStore.set) {
    return;
  }
  cookieStore.set(SESSION_COOKIE, input.accessToken, sessionCookieOptions(input.accessMaxAgeSeconds ?? 15 * 60));
  cookieStore.set(REFRESH_COOKIE, input.refreshToken, refreshCookieOptions(input.refreshMaxAgeSeconds ?? 30 * 24 * 60 * 60));
  cookieStore.set(ORG_SCOPE_COOKIE, input.identity.org_id, sessionCookieOptions(input.refreshMaxAgeSeconds ?? 30 * 24 * 60 * 60));
}

export function clearSessionCookies(cookieStore: CookieStoreLike) {
  cookieStore.delete?.(SESSION_COOKIE);
  cookieStore.delete?.(REFRESH_COOKIE);
  cookieStore.delete?.(ORG_SCOPE_COOKIE);
}

export async function requireSession(
  client: ControlApiClient,
  cookieStore: CookieStoreLike,
  options: {
    allowRefresh: boolean;
    expectedOrgId?: string;
  },
): Promise<SessionContext> {
  const tokens = readSessionTokens(cookieStore);
  if (!tokens.accessToken) {
    throw new AuthRequiredError();
  }

  let activeAccessToken = tokens.accessToken;
  let identity: Identity;
  try {
    const session = await client.validateSession(activeAccessToken);
    identity = session.identity;
  } catch (error) {
    if (!(error instanceof ControlApiError)) {
      throw error;
    }

    const refreshToken = tokens.refreshToken;
    if (!options.allowRefresh || !refreshToken || error.code !== "AUTH_EXPIRED_TOKEN") {
      if (error.code === "AUTH_INVALID_TOKEN" || error.code === "AUTH_EXPIRED_TOKEN") {
        clearSessionCookies(cookieStore);
        throw new AuthRequiredError();
      }
      throw error;
    }

    try {
      const refreshed = await client.refreshSession(refreshToken);
      activeAccessToken = refreshed.access_token;
      const refreshedSession = await client.validateSession(activeAccessToken);
      identity = refreshedSession.identity;
      writeSessionCookies(cookieStore, {
        accessToken: refreshed.access_token,
        refreshToken: refreshed.refresh_token,
        identity,
        accessMaxAgeSeconds: refreshed.expires_in_seconds,
      });
    } catch (refreshError) {
      if (refreshError instanceof ControlApiError) {
        if (refreshError.code === "AUTH_INVALID_TOKEN" || refreshError.code === "AUTH_EXPIRED_TOKEN") {
          clearSessionCookies(cookieStore);
          throw new AuthRequiredError();
        }
      }
      throw refreshError;
    }
  }

  if (tokens.orgScope && tokens.orgScope !== identity.org_id) {
    clearSessionCookies(cookieStore);
    throw new TenantScopeError();
  }
  if (options.expectedOrgId && options.expectedOrgId !== identity.org_id) {
    throw new TenantScopeError();
  }

  if (options.allowRefresh && cookieStore.set) {
    cookieStore.set(ORG_SCOPE_COOKIE, identity.org_id, sessionCookieOptions(30 * 24 * 60 * 60));
  }

  return {
    accessToken: activeAccessToken,
    identity,
  };
}

function sessionCookieOptions(maxAge: number): SessionCookieOptions {
  return {
    httpOnly: true,
    secure: isSecureCookieEnvironment(),
    sameSite: "lax",
    path: "/",
    maxAge,
  };
}

function refreshCookieOptions(maxAge: number): SessionCookieOptions {
  return {
    httpOnly: true,
    secure: isSecureCookieEnvironment(),
    sameSite: "strict",
    path: "/",
    maxAge,
  };
}

function isSecureCookieEnvironment(): boolean {
  return process.env.NODE_ENV === "production";
}

import type { NextRequest } from "next/server";
import { NextResponse } from "next/server";

import { ORG_SCOPE_COOKIE, SESSION_COOKIE } from "@/lib/session";

const protectedPrefixes = ["/onboarding", "/policies", "/monitoring"];

export async function middleware(request: NextRequest) {
  const { pathname } = request.nextUrl;
  const isProtected = protectedPrefixes.some((prefix) => pathname.startsWith(prefix));
  if (!isProtected) {
    return NextResponse.next();
  }

  const accessToken = request.cookies.get(SESSION_COOKIE)?.value?.trim();
  const orgScope = request.cookies.get(ORG_SCOPE_COOKIE)?.value?.trim();
  if (!accessToken || !orgScope) {
    return redirectToLogin(request);
  }

  const baseUrl = process.env.NEXT_PUBLIC_CONTROL_API_BASE_URL?.trim();
  if (!baseUrl) {
    return redirectToLogin(request);
  }

  return validateSession(baseUrl, accessToken, orgScope, request);
}

async function validateSession(baseUrl: string, accessToken: string, orgScope: string, request: NextRequest) {
  let sessionOrgId = "";
  try {
    const response = await fetch(`${baseUrl.replace(/\/$/, "")}/v1/auth/session`, {
      method: "GET",
      headers: {
        Accept: "application/json",
        Authorization: `Bearer ${accessToken}`,
      },
      cache: "no-store",
    });
    if (!response.ok) {
      return redirectToLogin(request);
    }
    const body = (await response.json()) as {
      identity?: {
        org_id?: string;
      };
    };
    sessionOrgId = body.identity?.org_id?.trim() ?? "";
  } catch {
    return redirectToLogin(request);
  }

  if (sessionOrgId === "" || sessionOrgId !== orgScope) {
    return redirectToLogin(request);
  }

  const orgInQuery = request.nextUrl.searchParams.get("org_id")?.trim();
  if (orgInQuery && orgInQuery !== orgScope) {
    return redirectToLogin(request);
  }

  const headers = new Headers(request.headers);
  headers.set("x-portal-org", orgScope);
  return NextResponse.next({
    request: {
      headers,
    },
  });
}

export const config = {
  matcher: ["/onboarding/:path*", "/policies/:path*", "/monitoring/:path*"],
};

function redirectToLogin(request: NextRequest) {
  const url = request.nextUrl.clone();
  url.pathname = "/login";
  url.searchParams.set("next", request.nextUrl.pathname + request.nextUrl.search);
  return NextResponse.redirect(url);
}

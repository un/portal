import { afterEach, beforeEach, describe, expect, it } from "vitest";
import { NextRequest } from "next/server";

import { middleware } from "@/middleware";

describe("web session middleware", () => {
  const originalFetch = global.fetch;

  beforeEach(() => {
    process.env.NEXT_PUBLIC_CONTROL_API_BASE_URL = "http://backend.test";
  });

  afterEach(() => {
    global.fetch = originalFetch;
  });

  it("redirects unauthenticated access for protected routes", async () => {
    const request = new NextRequest("http://localhost:3000/policies");
    const response = await middleware(request);

    expect(response.status).toBe(307);
    expect(response.headers.get("location")).toContain("/login");
    expect(response.headers.get("location")).toContain("next=%2Fpolicies");
  });

  it("redirects when org query scope mismatches cookie scope", async () => {
    global.fetch = async () =>
      new Response(JSON.stringify({ identity: { org_id: "org-a" } }), {
        status: 200,
        headers: { "content-type": "application/json" },
      });

    const request = new NextRequest("http://localhost:3000/monitoring?org_id=org-b", {
      headers: {
        cookie: "portal_session=at_123; portal_org=org-a",
      },
    });
    const response = await middleware(request);

    expect(response.status).toBe(307);
    expect(response.headers.get("location")).toContain("/login");
  });

  it("allows protected routes when session and scope cookies are present", async () => {
    global.fetch = async () =>
      new Response(JSON.stringify({ identity: { org_id: "org-a" } }), {
        status: 200,
        headers: { "content-type": "application/json" },
      });

    const request = new NextRequest("http://localhost:3000/onboarding", {
      headers: {
        cookie: "portal_session=at_123; portal_org=org-a",
      },
    });
    const response = await middleware(request);

    expect(response.status).toBe(200);
    expect(response.headers.get("location")).toBeNull();
  });
});

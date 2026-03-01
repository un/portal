import { cookies } from "next/headers";
import { NextResponse } from "next/server";

import {
  createNetwork,
  enrollNode,
  loadAuditFeed,
  loadMonitoringSnapshot,
  loadPolicies,
  revokeNode,
  savePolicy,
} from "@/lib/admin-workflows";
import { ControlApiError, createControlApiClient } from "@/lib/control-api";
import { redactSensitiveText } from "@/lib/redaction";
import { AuthRequiredError, TenantScopeError } from "@/lib/session";

export async function createWorkflowDeps() {
  return {
    client: createControlApiClient(),
    cookieStore: await cookies(),
  };
}

export function toErrorResponse(error: unknown) {
  if (error instanceof AuthRequiredError) {
    return NextResponse.json({ error: error.message }, { status: 401 });
  }
  if (error instanceof TenantScopeError) {
    return NextResponse.json({ error: error.message }, { status: 403 });
  }
  if (error instanceof ControlApiError) {
    return NextResponse.json(
      {
        error: redactSensitiveText(error.message),
        code: error.code,
        retry: error.retry,
        request_id: error.requestId,
      },
      { status: error.status || 502 },
    );
  }
  return NextResponse.json({ error: "unexpected error" }, { status: 500 });
}

export { createNetwork, enrollNode, loadAuditFeed, loadMonitoringSnapshot, loadPolicies, revokeNode, savePolicy };

import { NextResponse } from "next/server";

import { createWorkflowDeps, loadAuditFeed, toErrorResponse } from "@/app/api/web/_shared";

export async function GET(request: Request) {
  try {
    const url = new URL(request.url);
    const networkId = url.searchParams.get("network_id")?.trim();
    const cursor = url.searchParams.get("cursor")?.trim();
    const limitRaw = url.searchParams.get("limit")?.trim();
    const limit = limitRaw ? Number.parseInt(limitRaw, 10) : undefined;
    if (limitRaw && (!Number.isInteger(limit) || (limit ?? 0) < 1 || (limit ?? 0) > 200)) {
      return NextResponse.json({ error: "limit must be an integer in 1..200" }, { status: 400 });
    }

    const deps = await createWorkflowDeps();
    const response = await loadAuditFeed(deps, {
      network_id: networkId === "" ? undefined : networkId,
      cursor: cursor === "" ? undefined : cursor,
      limit,
    });
    return NextResponse.json(response);
  } catch (error) {
    return toErrorResponse(error);
  }
}

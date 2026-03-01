import { NextResponse } from "next/server";

import { createWorkflowDeps, revokeNode, toErrorResponse } from "@/app/api/web/_shared";

export async function POST(request: Request) {
  try {
    const payload = (await request.json()) as Partial<{
      node_id: string;
      reason: string;
      network_id: string;
    }>;
    if (typeof payload.node_id !== "string" || payload.node_id.trim() === "") {
      return NextResponse.json({ error: "node_id is required" }, { status: 400 });
    }
    if (typeof payload.reason !== "string" || payload.reason.trim() === "") {
      return NextResponse.json({ error: "reason is required" }, { status: 400 });
    }
    if (typeof payload.network_id !== "string" || payload.network_id.trim() === "") {
      return NextResponse.json({ error: "network_id is required" }, { status: 400 });
    }

    const deps = await createWorkflowDeps();
    const response = await revokeNode(deps, {
      node_id: payload.node_id,
      reason: payload.reason,
      network_id: payload.network_id,
    });
    return NextResponse.json(response);
  } catch (error) {
    return toErrorResponse(error);
  }
}

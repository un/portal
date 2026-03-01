import { NextResponse } from "next/server";

import { createWorkflowDeps, loadMonitoringSnapshot, toErrorResponse } from "@/app/api/web/_shared";

export async function GET(request: Request) {
  try {
    const url = new URL(request.url);
    const networkId = url.searchParams.get("network_id")?.trim() ?? "";
    const nodeId = url.searchParams.get("node_id")?.trim();
    const cursor = url.searchParams.get("cursor")?.trim();
    if (networkId === "") {
      return NextResponse.json({ error: "network_id is required" }, { status: 400 });
    }

    const deps = await createWorkflowDeps();
    const monitoring = await loadMonitoringSnapshot(deps, {
      network_id: networkId,
      node_id: nodeId === "" ? undefined : nodeId,
      cursor: cursor === "" ? undefined : cursor,
    });
    return NextResponse.json(monitoring);
  } catch (error) {
    return toErrorResponse(error);
  }
}

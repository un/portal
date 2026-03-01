import { NextResponse } from "next/server";

import { createWorkflowDeps, loadPolicies, savePolicy, toErrorResponse } from "@/app/api/web/_shared";
import type { PolicyAction } from "@/lib/control-api";

export async function GET(request: Request) {
  try {
    const url = new URL(request.url);
    const networkId = url.searchParams.get("network_id")?.trim() ?? "";
    if (networkId === "") {
      return NextResponse.json({ error: "network_id is required" }, { status: 400 });
    }
    const deps = await createWorkflowDeps();
    const items = await loadPolicies(deps, networkId);
    return NextResponse.json({ items });
  } catch (error) {
    return toErrorResponse(error);
  }
}

export async function PUT(request: Request) {
  try {
    const payload = (await request.json()) as Partial<{
      network_id: string;
      server_node_id: string;
      remote_port: number;
      action: PolicyAction;
    }>;
    const remotePort = payload.remote_port;

    if (typeof payload.network_id !== "string" || payload.network_id.trim() === "") {
      return NextResponse.json({ error: "network_id is required" }, { status: 400 });
    }
    if (typeof payload.server_node_id !== "string" || payload.server_node_id.trim() === "") {
      return NextResponse.json({ error: "server_node_id is required" }, { status: 400 });
    }
    if (typeof remotePort !== "number" || !Number.isInteger(remotePort) || remotePort < 1 || remotePort > 65535) {
      return NextResponse.json({ error: "remote_port must be an integer in 1..65535" }, { status: 400 });
    }
    if (payload.action !== "allow" && payload.action !== "deny") {
      return NextResponse.json({ error: "action must be allow or deny" }, { status: 400 });
    }

    const deps = await createWorkflowDeps();
    const policy = await savePolicy(deps, {
      network_id: payload.network_id,
      server_node_id: payload.server_node_id,
      remote_port: remotePort,
      action: payload.action,
    });
    return NextResponse.json({ policy });
  } catch (error) {
    return toErrorResponse(error);
  }
}

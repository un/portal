import { NextResponse } from "next/server";

import { createWorkflowDeps, enrollNode, toErrorResponse } from "@/app/api/web/_shared";

export async function POST(request: Request) {
  try {
    const payload = (await request.json()) as Partial<{ network_id: string; display_name: string }>;
    if (typeof payload.network_id !== "string" || payload.network_id.trim() === "") {
      return NextResponse.json({ error: "network_id is required" }, { status: 400 });
    }
    if (typeof payload.display_name !== "string" || payload.display_name.trim() === "") {
      return NextResponse.json({ error: "display_name is required" }, { status: 400 });
    }

    const deps = await createWorkflowDeps();
    const bundle = await enrollNode(deps, {
      network_id: payload.network_id,
      display_name: payload.display_name,
    });
    return NextResponse.json({ bundle });
  } catch (error) {
    return toErrorResponse(error);
  }
}

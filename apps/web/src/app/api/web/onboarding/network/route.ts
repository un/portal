import { NextResponse } from "next/server";

import { createNetwork, createWorkflowDeps, toErrorResponse } from "@/app/api/web/_shared";

export async function POST(request: Request) {
  try {
    const payload = (await request.json()) as Partial<{ name: string; cidr: string }>;
    if (typeof payload.name !== "string" || payload.name.trim() === "") {
      return NextResponse.json({ error: "network name is required" }, { status: 400 });
    }
    if (typeof payload.cidr !== "string" || payload.cidr.trim() === "") {
      return NextResponse.json({ error: "network cidr is required" }, { status: 400 });
    }

    const deps = await createWorkflowDeps();
    const network = await createNetwork(deps, {
      name: payload.name,
      cidr: payload.cidr,
    });
    return NextResponse.json({ network });
  } catch (error) {
    return toErrorResponse(error);
  }
}

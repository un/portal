import fs from "node:fs/promises";
import path from "node:path";
import { fileURLToPath } from "node:url";

import { describe, expect, it } from "vitest";

describe("runtime path isolation", () => {
  it("does not reference removed in-memory control-plane store in app routes", async () => {
    const thisDir = path.dirname(fileURLToPath(import.meta.url));
    const appRoot = path.resolve(thisDir, "..", "app");
    const files = await listFiles(appRoot);
    const sourceFiles = files.filter((file) => file.endsWith(".ts") || file.endsWith(".tsx"));

    for (const file of sourceFiles) {
      const content = await fs.readFile(file, "utf-8");
      expect(content).not.toContain("lib/control-plane");
      expect(content).not.toContain("createControlPlaneStore");
      expect(content).not.toContain("buildOnboardingPreview");
      expect(content).not.toContain("buildPolicyMonitoringPreview");
    }
  });
});

async function listFiles(root: string): Promise<string[]> {
  const entries = await fs.readdir(root, { withFileTypes: true });
  const files: string[] = [];
  for (const entry of entries) {
    const absolutePath = path.join(root, entry.name);
    if (entry.isDirectory()) {
      files.push(...(await listFiles(absolutePath)));
      continue;
    }
    files.push(absolutePath);
  }
  return files;
}

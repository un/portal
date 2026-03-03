import { chmodSync, mkdirSync } from "node:fs";
import { dirname, join, resolve } from "node:path";
import { fileURLToPath } from "node:url";
import { spawnSync } from "node:child_process";

const scriptDir = dirname(fileURLToPath(import.meta.url));
const packageDir = resolve(scriptDir, "..");
const repoRoot = resolve(packageDir, "..", "..");
const portalmapAppDir = join(repoRoot, "apps", "portalmap");
const outputDir = join(packageDir, "bin");
const outputPath = join(outputDir, "portalmap");

mkdirSync(outputDir, { recursive: true });

const goBinary = process.env.GO || "go";
const result = spawnSync(
  goBinary,
  ["build", "-trimpath", "-o", outputPath, "./cmd/portalmap"],
  {
    cwd: portalmapAppDir,
    stdio: "inherit",
    env: {
      ...process.env,
      CGO_ENABLED: process.env.CGO_ENABLED || "0"
    }
  }
);

if (result.status !== 0) {
  process.exit(result.status ?? 1);
}

chmodSync(outputPath, 0o755);

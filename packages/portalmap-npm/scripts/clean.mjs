import { existsSync, rmSync } from "node:fs";
import { dirname, join, resolve } from "node:path";
import { fileURLToPath } from "node:url";

const scriptDir = dirname(fileURLToPath(import.meta.url));
const packageDir = resolve(scriptDir, "..");
const binaryPath = join(packageDir, "bin", "portalmap");

if (existsSync(binaryPath)) {
  rmSync(binaryPath);
}

// Run via GOOS=js GOARCH=wasm go test -exec="node test-runner.cjs" ./cmd/wasm.
// Go's JS launcher copies the entire environment into a small startup buffer.
// Test workers, like the browser worker, need no credentials or host settings.
const { execFileSync } = require("node:child_process");
const { join } = require("node:path");
const { tmpdir } = require("node:os");
const root = execFileSync("go", ["env", "GOROOT"], { encoding: "utf8" }).trim();
process.env = { TMPDIR: tmpdir() };
require(join(root, "lib", "wasm", "wasm_exec_node.js"));

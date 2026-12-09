"use strict";

const assert = require("node:assert/strict");
const { spawnSync } = require("node:child_process");
const fs = require("node:fs");
const os = require("node:os");
const path = require("node:path");
const test = require("node:test");
const { Worker } = require("node:worker_threads");

const repoRoot = path.resolve(__dirname, "..");

function runWasmWorker(wasmExecPath, wasmPath, checkSource) {
  return new Promise((resolve, reject) => {
    const code = `
      const { parentPort, workerData } = require("node:worker_threads");
      const fs = require("node:fs");
      globalThis.location = { origin: "http://127.0.0.1" };
      globalThis.fetch = () => new Promise(() => {});
      require(workerData.wasmExecPath);
      const go = new globalThis.Go();
      const bytes = fs.readFileSync(workerData.wasmPath);
      WebAssembly.instantiate(bytes, go.importObject).then(({ instance }) => {
        go.run(instance);
        const check = ${checkSource};
        const deadline = Date.now() + 10000;
        (function poll() {
          try {
            const result = check();
            if (result !== undefined) {
              parentPort.postMessage({ ok: true, result });
              return;
            }
          } catch (err) {
            parentPort.postMessage({ ok: false, error: err && err.stack ? err.stack : String(err) });
            return;
          }
          if (Date.now() > deadline) {
            parentPort.postMessage({ ok: false, error: "timed out waiting for WASM global export" });
            return;
          }
          setTimeout(poll, 10);
        })();
      }).catch((err) => parentPort.postMessage({ ok: false, error: err && err.stack ? err.stack : String(err) }));
    `;
    const worker = new Worker(code, { eval: true, workerData: { wasmExecPath, wasmPath } });
    const cleanup = () => worker.terminate().catch(() => {});
    worker.once("message", (msg) => {
      cleanup().then(() => {
        if (msg.ok) resolve(msg.result);
        else reject(new Error(msg.error));
      });
    });
    worker.once("error", (err) => cleanup().then(() => reject(err)));
  });
}

test("editor-model and ride WASM modules instantiate and answer JS bridge calls", { timeout: 120000 }, async (t) => {
  const goBin = process.env.PODSIM_GO || "go";
  const version = spawnSync(goBin, ["version"], { encoding: "utf8" });
  if (version.error) {
    if (process.env.PODSIM_REQUIRE_GO) throw version.error;
    t.skip("Go not installed");
    return;
  }
  assert.equal(version.status, 0, version.stderr);

  const goroot = spawnSync(goBin, ["env", "GOROOT"], { encoding: "utf8" });
  assert.equal(goroot.status, 0, goroot.stderr);
  const wasmExecPath = path.join(goroot.stdout.trim(), "lib", "wasm", "wasm_exec.js");
  assert.ok(fs.existsSync(wasmExecPath), `missing ${wasmExecPath}`);

  const parent = path.join(process.env.TMPDIR || os.tmpdir(), "podsim", "wasm-smoke");
  fs.mkdirSync(parent, { recursive: true });
  const dir = fs.mkdtempSync(path.join(parent, "run-"));
  t.after(() => fs.rmSync(dir, { recursive: true, force: true }));

  const env = { ...process.env, GOOS: "js", GOARCH: "wasm" };
  for (const [pkg, out] of [["./cmd/editormodel", "editor-model.wasm"], ["./cmd/ride", "ride.wasm"]]) {
    const built = spawnSync(goBin, ["build", "-trimpath", "-o", path.join(dir, out), pkg], { cwd: repoRoot, env, encoding: "utf8" });
    assert.equal(built.status, 0, `build ${pkg}: ${built.stderr}`);
  }

  const editorResult = await runWasmWorker(
    wasmExecPath,
    path.join(dir, "editor-model.wasm"),
    `() => {
      if (typeof globalThis.podsimEditorCall !== "function") return undefined;
      const bad = JSON.parse(globalThis.podsimEditorCall(123));
      const reply = JSON.parse(globalThis.podsimEditorCall(JSON.stringify({ op: "checks", project: {} })));
      return { bad, reply };
    }`
  );
  assert.match(editorResult.bad.error, /JSON request/);
  assert.ok(editorResult.reply.checks && Array.isArray(editorResult.reply.checks.errors) && editorResult.reply.checks.errors.length > 0, "editor model returned validation checks");

  const rideResult = await runWasmWorker(
    wasmExecPath,
    path.join(dir, "ride.wasm"),
    `() => {
      if (!globalThis.podsimRide) return undefined;
      const api = globalThis.podsimRide;
      const frame = api.frame(new Float64Array(6));
      return {
        methods: ["topology", "frame", "pods", "ids", "bays", "hud", "buildChanged"].every((name) => typeof api[name] === "function"),
        buildChanged: api.buildChanged(),
        topology: api.topology(),
        count: frame.count,
      };
    }`
  );
  assert.equal(rideResult.methods, true);
  assert.equal(rideResult.buildChanged, false);
  assert.equal(rideResult.topology, null);
  assert.equal(rideResult.count, 0);
});

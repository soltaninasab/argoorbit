import { test } from "node:test";
import assert from "node:assert/strict";
import vm from "node:vm";
import { readFileSync } from "node:fs";
test("bundle registers system and resource views without its own React runtime", () => {
  const calls = [];
  const extensionsAPI = {
    registerSystemLevelExtension: (...args) => calls.push(args),
    registerResourceExtension: (...args) => calls.push(args),
  };
  vm.runInNewContext(
    readFileSync(
      process.env.ARGOORBIT_TEST_BUNDLE ??
        new URL("../dist/extension-argoorbit.js", import.meta.url),
      "utf8",
    ),
    { extensionsAPI },
  );
  assert.deepEqual(
    calls.map((args) => args.slice(1)),
    [
      ["ArgoOrbit", "/argoorbit", "fa-satellite"],
      ["**", "**", "ArgoOrbit"],
    ],
  );
  assert.ok(calls.every(([component]) => typeof component === "function"));
});

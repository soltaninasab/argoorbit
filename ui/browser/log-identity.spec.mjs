import {test, expect} from "@playwright/test";

const app = {
  metadata: {name: "same-name", namespace: "argocd", uid: "old-uid"},
  spec: {project: "ops", destination: {name: "east", namespace: "apps"}}
};

async function render(page, application) {
  await page.evaluate(value => window.renderResourceFixture(value), application);
}

test("log results clear when the host changes Application identity or destination", async ({page}) => {
  let calls = 0;
  let releasePending;
  const pending = new Promise(resolve => { releasePending = resolve; });
  let handled;
  const pendingHandled = new Promise(resolve => { handled = resolve; });
  let started;
  const requestStarted = new Promise(resolve => { started = resolve; });
  await page.route("**/extensions/argoorbit/v1/logs?*", async route => {
    const headers = route.request().headers();
    expect(headers["argocd-application-name"]).toBe("argocd:same-name");
    expect(headers["argocd-project-name"]).toBe("ops");
    calls++;
    const record = calls === 1 ? "old-application-log" : "late-destination-log";
    if (calls === 2) {
      started();
      await pending;
    }
    await route.fulfill({json: [{time: ["2026-01-01T00:00:00Z"], message: [record]}]}).catch(() => {
      // The old component aborts its request when its identity changes.
    });
    if (record === "late-destination-log") handled();
  });
  await page.goto("/?resource-fixture=1");
  await render(page, app);
  await page.getByLabel("Message contains").fill("old");
  await page.getByRole("button", {name: "Search past hour"}).click();
  await expect(page.getByText("old-application-log", {exact: false}).first()).toBeVisible();

  const recreated = {...app, metadata: {...app.metadata, uid: "new-uid"}};
  await render(page, recreated);
  await expect(page.getByText("old-application-log", {exact: false})).toHaveCount(0);
  await expect(page.getByLabel("Message contains")).toHaveValue("");
  await page.getByRole("button", {name: "Search past hour"}).click();
  await requestStarted;
  await expect(page.getByRole("status")).toHaveText("Searching…");

  const aborted = page.waitForEvent("requestfailed", request => request.url().includes("/extensions/argoorbit/v1/logs"));
  const moved = {...recreated, spec: {...recreated.spec, destination: {name: "west", namespace: "apps"}}};
  await render(page, moved);
  await expect(page.getByRole("status")).toHaveText("");
  await aborted;
  releasePending();
  await pendingHandled;
  await expect(page.getByText("late-destination-log", {exact: false})).toHaveCount(0);

  await render(page, {...moved, metadata: {...moved.metadata, uid: undefined}});
  await expect(page.getByRole("status")).toHaveText("Historical logs require a current Application identity, named cluster, and destination namespace.");
  await expect(page.getByRole("button", {name: "Search past hour"})).toHaveCount(0);
  expect(calls).toBe(2);
});

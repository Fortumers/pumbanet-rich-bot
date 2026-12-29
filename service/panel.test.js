import test from "node:test";
import assert from "node:assert/strict";
import { panel } from "./panel.js";

test("SDK pagination uses individual cards for ownership and tolerates a deleted user", async () => {
  const calls = [];
  const cards = new Map([
    ["/api/v1/tariffs", [{ id: 8, name: "Standard" }]],
    ["/api/v1/users", { total: 3, items: [{ id: 7 }, { id: 8 }] }],
    [
      "/api/v1/users/7",
      {
        id: 7,
        name: "Example",
        state: "active",
        resets_at: "2030-01-01T00:00:00Z",
        tariff_id: 8,
        telegram: { id: 99 },
        sub_url: "https://sub.example/7",
      },
    ],
  ]);
  const api = panel("https://panel.example/api/v1", "mk_test", async (req) => {
    const url = new URL(req.url);
    assert.equal(req.headers.get("authorization"), "Bearer mk_test");
    assert.equal(req.redirect, "error");
    calls.push(url.pathname);
    if (url.pathname.endsWith("/users"))
      assert.equal(url.searchParams.get("offset"), "0");
    return Response.json(cards.get(url.pathname) ?? {}, {
      status: cards.has(url.pathname) ? 200 : 404,
    });
  });
  const result = await api.list(0, 2);
  assert.equal(result.next, 2);
  assert.equal(result.users.length, 1);
  assert.equal(result.users[0].tg_id, 99);
  assert.equal(result.users[0].tariff_name, "Standard");
  assert.equal(result.users[0].sub_url, undefined);
  assert.equal((await api.rpc("User", [7])).SDKLink, "https://sub.example/7");
  assert.equal((await api.rpc("User", [7])).SDKResetsAt, 1893456000);
  assert.deepEqual(await api.tariffNames(), ["Standard"]);
  await assert.rejects(api.rpc("Shop.Invoice", []));
  assert.ok(calls.every((path) => path.startsWith("/api/v1/")));
});

test("SDK refusals never expose a credential or a private panel URL", async () => {
  const api = panel(
    "https://secret.example/private/api/v1",
    "mk_secret",
    async () => Response.json({}, { status: 403 }),
  );
  await assert.rejects(
    api.rpc("Config", []),
    (err) => err.status === 403 && err.message === "SDK HTTP 403",
  );
});

test("same username has separate stable subscription names and only the new default name is patched", async () => {
  const cards = new Map([71, 72, 73, 74].map(id => [id, { id, name: "@demo", source: "bot", telegram: { id: 99, username: "demo" }, sub_url: `https://sub.example/${id}` }]));
  cards.get(73).telegram.id = 100;
  cards.get(74).name = "Custom name";
  const patches = [];
  const api = panel("https://panel.example/api/v1", "mk_test", async req => {
    const path = new URL(req.url).pathname;
    if (path.endsWith("/tariffs")) return Response.json([]);
    if (path.endsWith("/users")) return Response.json({total: 4, items: [...cards.keys()].map(id => ({id}))});
    const id = Number(path.split("/").at(-1));
    const card = cards.get(id);
    if (!card) return Response.json({}, {status:404});
    if (req.method === "PATCH") {
      const body = await req.json();
      assert.deepEqual(Object.keys(body), ["name"]);
      patches.push(id);
      card.name = body.name;
    }
    return Response.json(card);
  });
  assert.equal((await api.rpc("User", [71])).Name, "№71 · @demo");
  assert.equal((await api.rpc("User", [72])).Name, "№72 · @demo");
  assert.equal(await api.rpc("RenamePurchase", [72,99]), true);
  assert.equal(await api.rpc("RenamePurchase", [72,99]), false); // replay
  assert.equal(await api.rpc("RenamePurchase", [73,99]), false); // other owner
  assert.equal(await api.rpc("RenamePurchase", [74,99]), false); // custom name
  assert.deepEqual(patches, [72]);
  assert.equal(cards.get(71).name, "@demo");
  assert.equal(cards.get(72).name, "№72 · @demo");
  const u = await api.rpc("User", [72]);
  assert.equal(u.Name, "№72 · @demo");
  assert.equal(u.SDKLink, "https://sub.example/72");
  assert.equal(u.SDKOwner, 99);
  // No webhook: the panel subscriber reconciliation handles older default names too.
  // A transfer mismatch is never renamed by the payment-event path; the sync may
  // only rename names matching the current linked account, never custom labels.
  cards.get(73).telegram.username = "different_account";
  const page = await api.list(0, 4, true);
  assert.deepEqual(patches, [72,71]);
  assert.equal(cards.get(71).name, "№71 · @demo");
  assert.equal(cards.get(73).name, "@demo");
  assert.equal(cards.get(74).name, "Custom name");
  assert.equal(page.users.length, 4);
  await api.list(0, 4, true);
  assert.deepEqual(patches, [72,71]);
});

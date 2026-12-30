import { afterAll, afterEach, beforeAll, beforeEach, describe, expect, it, vi } from "vitest";
import { readFileSync } from "node:fs";
import { sign } from "hono/jwt";
import { createApp } from "../src/app.js";
import { loadConfig, loadJobConfig, type Config } from "../src/config.js";
import { createDb } from "../src/db.js";
import { hashPassword, verifyPassword } from "../src/password.js";
import { updateAllPrices } from "../src/price-update.js";
import { today } from "../src/time.js";
import { createYahooLookup, type YahooLookup } from "../src/yahoo.js";

const DATABASE_URL = process.env.TEST_DATABASE_URL;
if (!DATABASE_URL) throw new Error("TEST_DATABASE_URL (空の使い捨て DB) is required");

const cfg: Config = {
  databaseUrl: DATABASE_URL,
  yahooClientId: "yahoo-test-id",
  jwtSecret: "test-secret",
  allowedOrigins: ["https://app.example.com"],
};

// テストごとの専用スキーマに作るので、既存のテーブルには触れない
const schema = `test_${Date.now()}`;
const admin = createDb(DATABASE_URL);
const url = new URL(DATABASE_URL);
url.searchParams.set("search_path", schema);
const sql = createDb(url.toString());

const hit = { price: 599, imageUrl: "https://img.test/a.jpg", url: "https://shop.test/a" };
const yahoo = vi.fn<YahooLookup>();
const app = createApp({ cfg, sql, yahoo });

beforeAll(async () => {
  await admin.unsafe(`CREATE SCHEMA ${schema}`);
  await sql.unsafe(readFileSync(new URL("../db/schema.sql", import.meta.url), "utf8"));
});
beforeEach(async () => {
  await sql`DELETE FROM users`;
  yahoo.mockReset();
  yahoo.mockResolvedValue(hit);
});
afterEach(() => vi.unstubAllGlobals());
afterAll(async () => {
  await sql.end();
  await admin.unsafe(`DROP SCHEMA ${schema} CASCADE`);
  await admin.end();
});

const post = (path: string, body: unknown, token?: string) =>
  app.request(path, {
    method: "POST",
    headers: { "Content-Type": "application/json", ...(token ? { Authorization: `Bearer ${token}` } : {}) },
    body: typeof body === "string" ? body : JSON.stringify(body),
  });
const get = (token: string) => app.request("/items", { headers: { Authorization: `Bearer ${token}` } });

const signup = async (email = "a@example.com") => {
  const res = await post("/auth/signup", { email, password: "secret1" });
  expect(res.status).toBe(201);
  return ((await res.json()) as { token: string }).token;
};

const expectError = async (res: Response, status: number, error: string) => {
  expect(res.status).toBe(status);
  expect(await res.json()).toEqual({ error });
};

const jan = (n: number) => String(4900000000000 + n);
type Item = { id: string; janCode: string; prices: { date: string; value: number | null }[]; url: string };
const list = async (token: string) => ((await (await get(token)).json()) as { items: Item[] }).items;

describe("health / CORS", () => {
  it("GET /health", async () => {
    const res = await app.request("/health");
    expect(res.status).toBe(200);
    expect(await res.json()).toEqual({ ok: true });
  });
  it("allows only listed origins", async () => {
    const ok = await app.request("/items", {
      method: "OPTIONS",
      headers: { Origin: "https://app.example.com", "Access-Control-Request-Method": "PATCH" },
    });
    expect(ok.headers.get("access-control-allow-methods")).toBe("GET,POST,PATCH,OPTIONS");
    expect(ok.headers.get("access-control-allow-headers")).toBe("Authorization,Content-Type");
    expect(ok.headers.get("access-control-allow-origin")).toBe("https://app.example.com");
    const ng = await app.request("/health", { headers: { Origin: "https://evil.example.com" } });
    expect(ng.headers.get("access-control-allow-origin")).toBeNull();
  });
});

describe("auth", () => {
  it("signup, duplicate, login", async () => {
    await signup("a@example.com");
    await expectError(await post("/auth/signup", { email: " A@Example.com ", password: "secret1" }), 409, "email_taken");

    const ok = await post("/auth/login", { email: "A@example.com", password: "secret1" });
    expect(ok.status).toBe(200);
    expect(Object.keys((await ok.json()) as object)).toEqual(["token"]);

    await expectError(await post("/auth/login", { email: "a@example.com", password: "wrong-1" }), 401, "invalid_credentials");
    await expectError(await post("/auth/login", { email: "no@example.com", password: "secret1" }), 401, "invalid_credentials");
    await expectError(await post("/auth/login", "not json"), 401, "invalid_credentials");
  });
  it("rejects invalid signup", async () => {
    for (const body of [{ email: "a@example.com", password: "12345" }, { email: "bad", password: "secret1" }, {}, "x", "null"]) {
      await expectError(await post("/auth/signup", body), 400, "invalid_input");
    }
    await expectError(await post("/auth/signup", { email: "a@example.com", password: "x".repeat(20000) }), 400, "invalid_input");
  });
  it("rejects missing, forged and expired tokens", async () => {
    await expectError(await app.request("/items"), 401, "unauthorized");
    await expectError(await post("/items", {}), 401, "unauthorized");
    await expectError(await get("bad.token.here"), 401, "unauthorized");
    const exp = Math.floor(Date.now() / 1000);
    await expectError(await get(await sign({ sub: "x", exp: exp + 60 }, "other", "HS256")), 401, "unauthorized");
    await expectError(await get(await sign({ sub: "x", exp: exp - 60 }, cfg.jwtSecret, "HS256")), 401, "unauthorized");
  });
  it("hashes passwords", async () => {
    const h = await hashPassword("secret1");
    expect(await verifyPassword("secret1", h)).toBe(true);
    expect(await verifyPassword("secret2", h)).toBe(false);
    expect(await verifyPassword("x", "garbage")).toBe(false);
  });
});

describe("items", () => {
  it("registers and lists per user", async () => {
    const t1 = await signup();
    const t2 = await signup("b@example.com");
    const res = await post("/items", { janCode: jan(1), itemName: "ピュレグミ", condition: "new" }, t1);
    expect(res.status).toBe(201);
    const { item } = (await res.json()) as { item: Item };
    expect(item).toEqual({
      id: expect.any(String),
      janCode: jan(1),
      itemName: "ピュレグミ",
      condition: "new",
      imageId: hit.imageUrl,
      url: hit.url,
      prices: [{ date: today(), value: 599 }],
    });
    expect(yahoo).toHaveBeenCalledWith(jan(1), "new");
    expect(await list(t1)).toEqual([item]);
    expect(await list(t2)).toEqual([]);
  });

  it("validates input", async () => {
    const t = await signup();
    for (const body of [
      { janCode: "123", itemName: "a" },
      { janCode: 4900000000001, itemName: "a" },
      { janCode: jan(1), itemName: "  " },
      { janCode: jan(1) },
      { janCode: jan(1), itemName: "a", condition: "broken" },
    ]) {
      await expectError(await post("/items", body, t), 400, "invalid_input");
    }
    expect(yahoo).not.toHaveBeenCalled();
  });

  it("treats condition as part of the duplicate key", async () => {
    const t = await signup();
    const add = (condition?: string) => post("/items", { janCode: jan(1), itemName: "a", condition }, t);
    expect((await add()).status).toBe(201);
    await expectError(await add(), 409, "duplicate_item");
    expect((await add("new")).status).toBe(201);
    await expectError(await add("new"), 409, "duplicate_item");
    expect((await add("used")).status).toBe(201);
  });

  it("maps upstream results", async () => {
    const t = await signup();
    yahoo.mockResolvedValueOnce(null);
    await expectError(await post("/items", { janCode: jan(1), itemName: "a" }, t), 404, "item_not_found");
    yahoo.mockRejectedValueOnce(new Error("boom"));
    await expectError(await post("/items", { janCode: jan(1), itemName: "a" }, t), 502, "upstream_error");
    expect(await list(t)).toEqual([]);
  });

  it("enforces the 30 item limit, also under concurrency", async () => {
    const t = await signup();
    for (let i = 0; i < 29; i++) {
      expect((await post("/items", { janCode: jan(i), itemName: "a" }, t)).status).toBe(201);
    }
    const res = await Promise.all([100, 101, 102].map((i) => post("/items", { janCode: jan(i), itemName: "a" }, t)));
    expect(res.map((r) => r.status).sort()).toEqual([201, 429, 429]);
    await expectError(await post("/items", { janCode: jan(200), itemName: "a" }, t), 429, "item_limit");
    expect(await list(t)).toHaveLength(30);
  });

  it("does not register the same item twice concurrently", async () => {
    const t = await signup();
    const res = await Promise.all([1, 2].map(() => post("/items", { janCode: jan(1), itemName: "a" }, t)));
    expect(res.map((r) => r.status).sort()).toEqual([201, 409]);
  });

  it("401 when the user no longer exists", async () => {
    const t = await signup();
    await sql`DELETE FROM users`;
    await expectError(await post("/items", { janCode: jan(1), itemName: "a" }, t), 401, "unauthorized");
  });
});

describe("rename item", () => {
  const patch = (id: string, body: unknown, token?: string) =>
    app.request(`/items/${id}`, {
      method: "PATCH",
      headers: { "Content-Type": "application/json", ...(token ? { Authorization: `Bearer ${token}` } : {}) },
      body: JSON.stringify(body),
    });

  it("renames only the owner's item", async () => {
    const owner = await signup();
    const other = await signup("b@example.com");
    await post("/items", { janCode: jan(1), itemName: "old" }, owner);
    const [before] = await list(owner);

    const res = await patch(before!.id, { itemName: " new " }, owner);
    expect(res.status).toBe(200);
    expect(await res.json()).toEqual({ item: { ...before, itemName: "new" } });

    for (const body of [{ itemName: "" }, { itemName: "  " }, {}, { itemName: 1 }]) {
      await expectError(await patch(before!.id, body, owner), 400, "invalid_input");
    }
    await expectError(await patch(before!.id, { itemName: "x" }, other), 404, "item_not_found");
    await expectError(await patch("00000000-0000-0000-0000-000000000000", { itemName: "x" }, owner), 404, "item_not_found");
    await expectError(await patch("not-a-uuid", { itemName: "x" }, owner), 404, "item_not_found");
    await expectError(await patch(before!.id, { itemName: "x" }), 401, "unauthorized");
    expect(await list(owner)).toEqual([{ ...before, itemName: "new" }]);
  });
});

describe("price update job", () => {
  it("appends once per day and continues after a failure", async () => {
    const t = await signup();
    for (const i of [1, 2, 3]) await post("/items", { janCode: jan(i), itemName: "a", condition: "new" }, t);

    const job: YahooLookup = async (janCode) => {
      if (janCode === jan(1)) throw new Error("boom");
      if (janCode === jan(2)) return null;
      return { ...hit, price: 700, url: "https://shop.test/b" };
    };
    const date = "2999/01/01";
    vi.spyOn(console, "error").mockImplementation(() => {});
    expect(await updateAllPrices({ sql, yahoo: job, date, intervalMs: 0 })).toEqual({ total: 3, updated: 2, failed: 1 });

    const items = await list(t);
    expect(items.map((i) => i.prices.slice(1))).toEqual([[], [{ date, value: null }], [{ date, value: 700 }]]);
    expect(items.map((i) => i.url)).toEqual([hit.url, "", "https://shop.test/b"]);

    // 再実行は失敗した 1 件だけ
    expect(await updateAllPrices({ sql, yahoo, date, intervalMs: 0 })).toEqual({ total: 1, updated: 1, failed: 0 });
    expect((await list(t)).every((i) => i.prices.length === 2)).toBe(true);
    vi.restoreAllMocks();
  });

  it("formats the date in Asia/Tokyo", () => {
    expect(today(new Date("2026-12-31T14:59:59Z"))).toBe("2026/12/31");
    expect(today(new Date("2026-12-31T15:00:00Z"))).toBe("2027/01/01");
  });
});

describe("yahoo client", () => {
  const stub = (res: Response) => {
    const f = vi.fn(async (_url: string) => res);
    vi.stubGlobal("fetch", f);
    return f;
  };
  const lookup = createYahooLookup("cid");

  it("asks for the cheapest item with free shipping", async () => {
    const f = stub(Response.json({ hits: [{ price: 10, url: "u", image: { medium: "m" } }] }));
    expect(await lookup(jan(1), "used")).toEqual({ price: 10, url: "u", imageUrl: "m" });
    const q = new URL(f.mock.calls[0]![0]).searchParams;
    expect(Object.fromEntries(q)).toEqual({
      appid: "cid", sort: "+price", results: "1", jan_code: jan(1), shipping: "free", condition: "used",
    });
  });
  it("omits condition for both / none", async () => {
    for (const c of ["both", null] as const) {
      const f = stub(Response.json({ hits: [] }));
      expect(await lookup(jan(1), c)).toBeNull();
      expect(new URL(f.mock.calls[0]![0]).searchParams.has("condition")).toBe(false);
    }
  });
  it("throws on API failures", async () => {
    stub(new Response("no", { status: 429 }));
    await expect(lookup(jan(1), null)).rejects.toThrow("429");
    stub(Response.json({}));
    await expect(lookup(jan(1), null)).rejects.toThrow("unexpected");
  });
});

describe("config", () => {
  it("requires secrets; the job does not need JWT_SECRET", () => {
    const env = { DATABASE_URL: "d", YAHOO_CLIENT_ID: "y" };
    expect(loadJobConfig(env)).toEqual({ databaseUrl: "d", yahooClientId: "y" });
    expect(() => loadConfig(env)).toThrow("JWT_SECRET");
    expect(loadConfig({ ...env, JWT_SECRET: "j", ALLOWED_ORIGINS: "https://a, https://b" }).allowedOrigins).toEqual(["https://a", "https://b"]);
  });
});

import { Hono, type Context, type Next } from "hono";
import { bodyLimit } from "hono/body-limit";
import { cors } from "hono/cors";
import { sign, verify } from "hono/jwt";
import type { Config } from "./config.js";
import type { Sql } from "./db.js";
import { hashPassword, verifyPassword } from "./password.js";
import { today } from "./time.js";
import type { Condition, YahooHit, YahooLookup } from "./yahoo.js";

type Deps = { cfg: Config; sql: Sql; yahoo: YahooLookup };
type Env = { Variables: { userId: string } };
type Price = { date: string; value: number | null };

type ItemRow = {
  id: string;
  jan_code: string;
  item_name: string;
  condition: Condition | null;
  image_url: string;
  url: string;
  prices: Price[];
};

const TOKEN_TTL_SEC = 60 * 60 * 24 * 30;
const ITEM_LIMIT = 30;
const EMAIL_RE = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;
const CONDITIONS: readonly string[] = ["used", "new", "both"];
const UUID_RE = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i;

const pgCode = (e: unknown): string | undefined =>
  typeof e === "object" && e !== null && "code" in e ? String((e as { code: unknown }).code) : undefined;

// imageId は旧 Firestore のフィールド名 (中身は画像 URL)
const toItem = (r: ItemRow) => ({
  id: r.id,
  janCode: r.jan_code,
  itemName: r.item_name,
  condition: r.condition,
  imageId: r.image_url,
  url: r.url,
  prices: r.prices,
});

export const createApp = ({ cfg, sql, yahoo }: Deps) => {
  const app = new Hono<Env>();

  app.use(
    "*",
    cors({
      origin: (origin) => (cfg.allowedOrigins.includes(origin) ? origin : null),
      allowMethods: ["GET", "POST", "PATCH", "OPTIONS"],
      allowHeaders: ["Authorization", "Content-Type"],
      maxAge: 86400,
    })
  );
  app.use("*", bodyLimit({ maxSize: 16 * 1024, onError: (c) => c.json({ error: "invalid_input" }, 400) }));

  const issueToken = (id: string) =>
    sign({ sub: id, exp: Math.floor(Date.now() / 1000) + TOKEN_TTL_SEC }, cfg.jwtSecret, "HS256");

  const readBody = async (c: Context<Env>): Promise<Record<string, unknown>> => {
    const body: unknown = await c.req.json().catch(() => null);
    return typeof body === "object" && body !== null ? (body as Record<string, unknown>) : {};
  };

  const readCreds = async (c: Context<Env>) => {
    const { email, password } = await readBody(c);
    if (typeof email !== "string" || typeof password !== "string") return null;
    return { email: email.trim().toLowerCase(), password };
  };

  app.get("/health", (c) => c.json({ ok: true }));

  app.post("/auth/signup", async (c) => {
    const creds = await readCreds(c);
    if (!creds || !EMAIL_RE.test(creds.email) || creds.password.length < 6) {
      return c.json({ error: "invalid_input" }, 400);
    }
    const passwordHash = await hashPassword(creds.password);
    try {
      const [user] = await sql<{ id: string }[]>`
        INSERT INTO users (email, password_hash) VALUES (${creds.email}, ${passwordHash}) RETURNING id`;
      return c.json({ token: await issueToken(user!.id) }, 201);
    } catch (e) {
      if (pgCode(e) === "23505") return c.json({ error: "email_taken" }, 409);
      throw e;
    }
  });

  app.post("/auth/login", async (c) => {
    const creds = await readCreds(c);
    if (!creds) return c.json({ error: "invalid_credentials" }, 401);
    const [user] = await sql<{ id: string; password_hash: string }[]>`
      SELECT id, password_hash FROM users WHERE email = ${creds.email}`;
    if (!user || !(await verifyPassword(creds.password, user.password_hash))) {
      return c.json({ error: "invalid_credentials" }, 401);
    }
    return c.json({ token: await issueToken(user.id) });
  });

  const requireAuth = async (c: Context<Env>, next: Next): Promise<Response | void> => {
    const m = /^Bearer (.+)$/.exec(c.req.header("Authorization") ?? "");
    if (!m) return c.json({ error: "unauthorized" }, 401);
    try {
      const payload = await verify(m[1]!, cfg.jwtSecret, "HS256");
      if (typeof payload.sub !== "string") throw new Error("no sub");
      c.set("userId", payload.sub);
    } catch {
      return c.json({ error: "unauthorized" }, 401);
    }
    await next();
  };

  app.get("/items", requireAuth, async (c) => {
    const rows = await sql<ItemRow[]>`
      SELECT id, jan_code, item_name, condition, image_url, url, prices
      FROM items WHERE user_id = ${c.get("userId")} ORDER BY created_at, id`;
    return c.json({ items: rows.map(toItem) });
  });

  /** 登録できない理由。同じ条件の重複を先に調べる (旧クライアントと同じ順) */
  const rejection = async (db: Sql, userId: string, janCode: string, condition: Condition | null) => {
    const [r] = await db<{ total: number; duplicated: boolean }[]>`
      SELECT count(*)::int AS total,
             coalesce(bool_or(jan_code = ${janCode} AND condition IS NOT DISTINCT FROM ${condition}::text), false) AS duplicated
      FROM items WHERE user_id = ${userId}`;
    if (r!.duplicated) return { error: "duplicate_item", status: 409 } as const;
    if (r!.total >= ITEM_LIMIT) return { error: "item_limit", status: 429 } as const;
    return null;
  };

  app.post("/items", requireAuth, async (c) => {
    const body = await readBody(c);
    const janCode = body.janCode;
    const itemName = typeof body.itemName === "string" ? body.itemName.trim() : "";
    const rawCondition = body.condition ?? null;
    if (
      typeof janCode !== "string" ||
      !/^\d{13}$/.test(janCode) ||
      !itemName ||
      !(rawCondition === null || (typeof rawCondition === "string" && CONDITIONS.includes(rawCondition)))
    ) {
      return c.json({ error: "invalid_input" }, 400);
    }
    const condition = rawCondition as Condition | null;
    const userId = c.get("userId");

    // Yahoo を呼ぶ前に弾く
    const early = await rejection(sql, userId, janCode, condition);
    if (early) return c.json({ error: early.error }, early.status);

    let hit: YahooHit | null;
    try {
      hit = await yahoo(janCode, condition);
    } catch (e) {
      console.error("yahoo error", e instanceof Error ? e.message : e);
      return c.json({ error: "upstream_error" }, 502);
    }
    if (!hit) return c.json({ error: "item_not_found" }, 404);

    const prices: Price[] = [{ date: today(), value: hit.price }];
    // 同時登録で上限超過や重複が起きないよう、ユーザー行をロックして調べ直す
    const result = await sql.begin(async (tx) => {
      const [user] = await tx`SELECT id FROM users WHERE id = ${userId} FOR UPDATE`;
      if (!user) return { error: "unauthorized", status: 401 } as const;
      const late = await rejection(tx as unknown as Sql, userId, janCode, condition);
      if (late) return late;
      const [row] = await tx<ItemRow[]>`
        INSERT INTO items (user_id, jan_code, item_name, condition, image_url, url, prices)
        VALUES (${userId}, ${janCode}, ${itemName}, ${condition}, ${hit.imageUrl}, ${hit.url}, ${tx.json(prices)})
        RETURNING id, jan_code, item_name, condition, image_url, url, prices`;
      return { row: row! };
    });
    if ("error" in result) return c.json({ error: result.error }, result.status);
    return c.json({ item: toItem(result.row) }, 201);
  });

  app.patch("/items/:id", requireAuth, async (c) => {
    const body = await readBody(c);
    const itemName = typeof body.itemName === "string" ? body.itemName.trim() : "";
    if (!itemName) return c.json({ error: "invalid_input" }, 400);
    const id = c.req.param("id") ?? "";
    if (!UUID_RE.test(id)) return c.json({ error: "item_not_found" }, 404);
    const [row] = await sql<ItemRow[]>`
      UPDATE items SET item_name = ${itemName} WHERE id = ${id} AND user_id = ${c.get("userId")}
      RETURNING id, jan_code, item_name, condition, image_url, url, prices`;
    if (!row) return c.json({ error: "item_not_found" }, 404);
    return c.json({ item: toItem(row) });
  });

  app.onError((e, c) => {
    console.error("unhandled", e instanceof Error ? e.message : e);
    return c.json({ error: "internal_error" }, 500);
  });

  return app;
};

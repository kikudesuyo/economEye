import type { Sql } from "./db.js";
import { today } from "./time.js";
import type { Condition, YahooLookup } from "./yahoo.js";

type Options = {
  sql: Sql;
  yahoo: YahooLookup;
  date?: string;
  /** Yahoo!ショッピング API は 1 秒 1 リクエストまでなので間隔を空ける */
  intervalMs?: number;
};

/** その日の価格がまだ無い商品に 1 件追記する。何度実行しても同じ日の価格は増えない。 */
export const updateAllPrices = async ({ sql, yahoo, date = today(), intervalMs = 1100 }: Options) => {
  const items = await sql<{ id: string; jan_code: string; condition: Condition | null }[]>`
    SELECT id, jan_code, condition FROM items
    WHERE NOT prices @> ${sql.json([{ date }])}
    ORDER BY created_at, id`;

  let updated = 0;
  let failed = 0;
  for (const [i, item] of items.entries()) {
    if (i > 0 && intervalMs > 0) await new Promise((r) => setTimeout(r, intervalMs));
    // 1 件の失敗で残りの更新が止まらないようにする
    try {
      const hit = await yahoo(item.jan_code, item.condition);
      // 該当なしの日は value: null、url は空にする (旧実装と同じ)
      const rows = await sql`
        UPDATE items
        SET prices = prices || ${sql.json([{ date, value: hit?.price ?? null }])}, url = ${hit?.url ?? ""}
        WHERE id = ${item.id} AND NOT prices @> ${sql.json([{ date }])}
        RETURNING id`;
      updated += rows.length;
    } catch (e) {
      failed++;
      console.error(`failed to update item ${item.id}:`, e instanceof Error ? e.message : e);
    }
  }
  return { total: items.length, updated, failed };
};

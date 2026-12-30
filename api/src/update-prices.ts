// Cloud Run Job の入口 (HTTP では公開しない)
import { loadJobConfig } from "./config.js";
import { createDb } from "./db.js";
import { updateAllPrices } from "./price-update.js";
import { createYahooLookup } from "./yahoo.js";

const cfg = loadJobConfig();
const sql = createDb(cfg.databaseUrl);
try {
  const result = await updateAllPrices({ sql, yahoo: createYahooLookup(cfg.yahooClientId) });
  console.log(`price update: total=${result.total} updated=${result.updated} failed=${result.failed}`);
  // 失敗があれば非 0 で終える (ジョブの再試行は、未更新の商品だけを対象にする)
  if (result.failed > 0) process.exitCode = 1;
} finally {
  await sql.end();
}

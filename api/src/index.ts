import { serve } from "@hono/node-server";
import { createApp } from "./app.js";
import { loadConfig } from "./config.js";
import { createDb } from "./db.js";
import { createYahooLookup } from "./yahoo.js";

const cfg = loadConfig();
const sql = createDb(cfg.databaseUrl);
const app = createApp({ cfg, sql, yahoo: createYahooLookup(cfg.yahooClientId) });
const port = Number(process.env.PORT ?? 8080);

const server = serve({ fetch: app.fetch, port }, () => console.log(`listening on ${port}`));
const shutdown = () => {
  server.close(() => sql.end().finally(() => process.exit(0)));
};
process.on("SIGTERM", shutdown);
process.on("SIGINT", shutdown);

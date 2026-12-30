import { readFileSync } from "node:fs";
import { createDb } from "./db.js";

const url = process.env.DATABASE_URL;
if (!url) throw new Error("missing env: DATABASE_URL");
const sql = createDb(url);
await sql.unsafe(readFileSync(new URL("../db/schema.sql", import.meta.url), "utf8"));
await sql.end();
console.log("schema applied");

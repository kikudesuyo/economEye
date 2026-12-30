import postgres from "postgres";

export type Sql = postgres.Sql;

export const createDb = (url: string): Sql =>
  postgres(url, { ssl: url.includes("localhost") ? false : "require", max: 5, idle_timeout: 20, connect_timeout: 15 });

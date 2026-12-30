const need = (env: NodeJS.ProcessEnv, k: string): string => {
  const v = env[k];
  if (!v) throw new Error(`missing env: ${k}`);
  return v;
};

/** 価格更新ジョブが使う分だけ (JWT_SECRET は渡さない) */
export const loadJobConfig = (env: NodeJS.ProcessEnv = process.env) => ({
  databaseUrl: need(env, "DATABASE_URL"),
  yahooClientId: need(env, "YAHOO_CLIENT_ID"),
});

export const loadConfig = (env: NodeJS.ProcessEnv = process.env) => ({
  ...loadJobConfig(env),
  jwtSecret: need(env, "JWT_SECRET"),
  allowedOrigins: (env.ALLOWED_ORIGINS ?? "")
    .split(",")
    .map((s) => s.trim())
    .filter(Boolean),
});

export type Config = ReturnType<typeof loadConfig>;

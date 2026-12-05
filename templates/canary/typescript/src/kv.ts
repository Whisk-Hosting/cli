import { Redis } from "ioredis";

export type KVResult = {
  configured: boolean;
  key?: string;
  value?: string | null;
  ttl_seconds?: number;
  visits?: number;
  keys?: number;
  error?: string;
};

export const diagKV = async (key: string, value?: string, ttl?: number): Promise<KVResult> => {
  const url = process.env.WHISK_KV_URL;
  if (!url) return { configured: false };
  const redis = new Redis(url, { maxRetriesPerRequest: 2, connectTimeout: 5000 });
  try {
    const out: KVResult = { configured: true, key };
    if (value !== undefined && value !== "") {
      if (ttl && ttl > 0) {
        await redis.set(key, value, "EX", ttl);
        out.ttl_seconds = ttl;
      } else {
        await redis.set(key, value);
      }
    }
    out.value = await redis.get(key);
    out.visits = await redis.incr("diag:visits");
    out.keys = await redis.dbsize();
    return out;
  } catch (err) {
    return { configured: true, error: err instanceof Error ? err.message : String(err) };
  } finally {
    redis.disconnect();
  }
};

export type Condition = "used" | "new" | "both";

export type YahooHit = { price: number; imageUrl: string; url: string };

/** 最安値の 1 件。該当なしは null、API の失敗は例外。 */
export type YahooLookup = (janCode: string, condition: Condition | null) => Promise<YahooHit | null>;

const ENDPOINT = "https://shopping.yahooapis.jp/ShoppingWebService/V3/itemSearch";

type YahooResponse = {
  hits?: { price?: unknown; url?: unknown; image?: { medium?: unknown } }[];
};

export const createYahooLookup =
  (clientId: string): YahooLookup =>
  async (janCode, condition) => {
    const params = new URLSearchParams({
      appid: clientId,
      sort: "+price",
      results: "1",
      jan_code: janCode,
      shipping: "free",
    });
    // Yahoo の condition は used / new のみ。both は指定なし (=両方) にする
    if (condition === "used" || condition === "new") params.set("condition", condition);

    // URL には appid が含まれるので、エラーやログに URL を出さない
    const res = await fetch(`${ENDPOINT}?${params}`, { signal: AbortSignal.timeout(3000) });
    if (!res.ok) throw new Error(`yahoo api status ${res.status}`);
    const body = (await res.json()) as YahooResponse;
    if (!Array.isArray(body.hits)) throw new Error("yahoo api: unexpected response");
    const hit = body.hits[0];
    if (!hit) return null;
    if (typeof hit.price !== "number" || typeof hit.url !== "string") {
      throw new Error("yahoo api: unexpected response");
    }
    return {
      price: hit.price,
      url: hit.url,
      imageUrl: typeof hit.image?.medium === "string" ? hit.image.medium : "",
    };
  };

import { apiRequest, ApiError } from "@/api/client";
import { isValidName, isValidJanCode } from "@/utils/itemValidation";
import { ItemSearchParams, UserItemData } from "@/utils/types/items";

export const fetchUserItemData = async (): Promise<UserItemData[]> => {
  const { items } = await apiRequest<{ items: UserItemData[] }>("/items");
  return items;
};

export const updateItemName = async (id: string, itemName: string) => {
  const { item } = await apiRequest<{ item: UserItemData }>(
    `/items/${encodeURIComponent(id)}`,
    { method: "PATCH", body: { itemName } }
  );
  return item;
};

const registrationErrorMessage = (error: unknown) => {
  if (!(error instanceof ApiError)) {
    return "予期せぬエラーが発生しました。もう一度入力してください。";
  }
  switch (error.code) {
    case "item_not_found":
      return "入力した条件の商品は見つかりませんでした。";
    case "duplicate_item":
      return "入力した条件の商品は既に登録されています。";
    case "item_limit":
      return "登録できる商品数の上限に達しています。これ以上登録できません。";
    default:
      return "登録に失敗しました。もう一度入力してください";
  }
};

export const addNewItem = async (params: ItemSearchParams) => {
  if (!isValidJanCode(params.janCode)) {
    alert("JANコードが不正です。\n13桁の数字を入力してください。");
    throw new Error("JANコードが不正です。");
  }
  if (!isValidName(params.itemName)) {
    alert("商品名を入力してください");
    throw new Error("商品名が不正です。");
  }
  try {
    return await apiRequest<{ item: UserItemData }>("/items", {
      method: "POST",
      body: params,
    });
  } catch (error) {
    alert(registrationErrorMessage(error));
    throw new Error("登録に失敗しました。");
  }
};

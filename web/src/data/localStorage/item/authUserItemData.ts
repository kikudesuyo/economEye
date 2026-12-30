import { LocalStorageService } from "@/data/localStorage/localStorageService";
import { fetchUserItemData } from "@/api/items";
import { UserItemData } from "@/utils/types/items";

export const getAuthUserItemData = async () => {
  const localStorageService = new LocalStorageService();
  let authUserItemData =
    localStorageService.getFromLocalStorage("authUserItemData");
  // ローカルストレージにデータがない場合はサンプルデータをセット
  if (authUserItemData.length === 0) {
    authUserItemData = await fetchUserItemData();
    localStorageService.saveToLocalStorage<UserItemData[]>(
      "authUserItemData",
      authUserItemData
    );
  }
  return authUserItemData;
};

export const updateCachedItemName = (id: string, itemName: string) => {
  const localStorageService = new LocalStorageService();
  const items: UserItemData[] =
    localStorageService.getFromLocalStorage("authUserItemData");
  // キャッシュがない場合は次回の取得で反映される
  if (items.length === 0) {
    return;
  }
  localStorageService.saveToLocalStorage<UserItemData[]>(
    "authUserItemData",
    items.map((item) => (item.id === id ? { ...item, itemName } : item))
  );
};

export const removeAuthUserItemData = () => {
  const localStorageService = new LocalStorageService();
  localStorageService.removeFromLocalStorage("authUserItemData");
};

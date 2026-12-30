import { useState } from "react";

import { updateItemName } from "@/api/items";
import { useAuth } from "@/contexts/useAuth";
import { updateCachedItemName } from "@/data/localStorage/item/authUserItemData";
import Input from "@/components/Input";
import Button from "@/components/Button";
import { UserItemData } from "@/utils/types/items";
import red from "@/assets/imgs/tags/red.svg";

type Props = {
  item: UserItemData;
};

const ModalHeader = ({ item }: Props) => {
  const [itemName, setItemName] = useState<string>(item.itemName);
  const [canEdit, setCanEdit] = useState<boolean>(false);
  const { isAuthenticated } = useAuth();
  const saveItemName = async () => {
    // ゲストは表示上の変更のみ
    if (!isAuthenticated) return;
    try {
      const saved = await updateItemName(item.id, itemName);
      updateCachedItemName(saved.id, saved.itemName);
      // 一覧が保持しているデータにも反映する
      item.itemName = saved.itemName;
    } catch (error) {
      console.log(error);
    }
  };

  return (
    <div className="flex items-center justify-between border-b-2 border-stone-300">
      <img src={item.imageId} className="size-28 " alt="itemImage" />
      <div className="flex flex-col gap-2">
        <div className="flex items-center justify-end gap-1">
          <img className="size-6" src={red} alt="" />
          <p>タグ</p>
        </div>
        <div className="flex">
          {canEdit ? (
            <>
              <Input
                handler={(e) => setItemName(e.target.value)}
                label="✎"
                style="text-3xl items-center"
                placeholder="商品名を入力してください"
                type="text"
                value={itemName}
              />
              <Button
                label="保存"
                func={async () => {
                  setCanEdit(false);
                  await saveItemName();
                }}
              />
            </>
          ) : (
            <div className="flex gap-4">
              <p className="text-3xl">{itemName}</p>
              <Button
                label="編集"
                func={() => {
                  setCanEdit(true);
                }}
              />
            </div>
          )}
        </div>
      </div>
    </div>
  );
};

export default ModalHeader;

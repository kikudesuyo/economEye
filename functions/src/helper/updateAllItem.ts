import { HttpsError } from "firebase-functions/v2/https";
import { logger } from "firebase-functions/v2";

import { db, updateItem } from "@/helper/db";
import { ItemData } from "@/utils/type";
import { today } from "@/utils/time";

export async function updateAllItems() {
  const batch = db.batch();
  const itemRefs = db.collection("items").listDocuments();
  await Promise.all(
    (
      await itemRefs
    ).map(async (ref) => {
      const itemSnapshot = await ref.get();
      const itemData = itemSnapshot.data() as ItemData;
      // 1 件の取得失敗で全件の更新が止まらないようにする
      try {
        batch.update(ref, await updateItem(itemData));
      } catch (error) {
        logger.error(`Failed to update item ${ref.id}.`, error);
      }
    })
  );
  await batch.commit().catch(() => {
    throw new HttpsError("internal", "Failed to update item price.");
  });
  logger.info(`items colletion is updated on ${today()}.`);
  return { success: "items colletion is updated." };
}

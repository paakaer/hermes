import { and, desc, eq, gte, inArray, sql } from "drizzle-orm";
import type { Db } from "./client";
import { items, purchases, ITEM_STATUSES, type Item, type ItemStatus } from "./schema";

export type Actor = { email: string; name: string };

export const MAX_NAME_LENGTH = 80;
/** Bought items stay visible this long, so they can be put back on the list in one tap. */
export const RECENTLY_BOUGHT_MS = 7 * 24 * 60 * 60 * 1000;

export function isItemStatus(value: unknown): value is ItemStatus {
  return typeof value === "string" && (ITEM_STATUSES as readonly string[]).includes(value);
}

export function cleanName(raw: string): string {
  return raw.replace(/\s+/g, " ").trim().slice(0, MAX_NAME_LENGTH);
}

/**
 * Puts an item on the list as running low or out. If an item with the same
 * name (ignoring case) already exists, it is updated instead of duplicated.
 */
export function addItem(db: Db, rawName: string, status: Exclude<ItemStatus, "bought">, by: Actor, now = new Date()): Item {
  const name = cleanName(rawName);
  if (!name) throw new Error("Item name is empty");

  const existing = db
    .select()
    .from(items)
    .where(sql`lower(${items.name}) = lower(${name})`)
    .get();

  if (existing) {
    if (existing.status === status) return existing;
    return setStatus(db, existing.id, status, by, now)!;
  }

  return db
    .insert(items)
    .values({
      name,
      status,
      addedByEmail: by.email,
      addedByName: by.name,
      createdAt: now,
      statusChangedByName: by.name,
      statusChangedAt: now,
    })
    .returning()
    .get();
}

/**
 * Moves an item to a new state. Marking it bought also records a purchase.
 * Putting an item back on the list counts as adding it again, so "added by"
 * follows whoever noticed it was missing this time.
 */
export function setStatus(db: Db, id: number, status: ItemStatus, by: Actor, now = new Date()): Item | undefined {
  return db.transaction((tx) => {
    const current = tx.select().from(items).where(eq(items.id, id)).get();
    if (!current) return undefined;
    if (current.status === status) return current;

    const reAdded = current.status === "bought";
    const updated = tx
      .update(items)
      .set({
        status,
        statusChangedByName: by.name,
        statusChangedAt: now,
        ...(reAdded ? { addedByEmail: by.email, addedByName: by.name, createdAt: now } : {}),
      })
      .where(eq(items.id, id))
      .returning()
      .get();

    if (status === "bought") {
      tx.insert(purchases)
        .values({ itemId: id, itemName: current.name, boughtByEmail: by.email, boughtByName: by.name, boughtAt: now })
        .run();
    }
    return updated;
  });
}

export function deleteItem(db: Db, id: number): void {
  db.delete(items).where(eq(items.id, id)).run();
}

/** What the house needs: out first, then running low, newest first in each group. */
export function listNeeded(db: Db): Item[] {
  return db
    .select()
    .from(items)
    .where(inArray(items.status, ["out", "low"]))
    .orderBy(sql`case ${items.status} when 'out' then 0 else 1 end`, desc(items.statusChangedAt))
    .all();
}

export function listRecentlyBought(db: Db, now = new Date()): Item[] {
  return db
    .select()
    .from(items)
    .where(and(eq(items.status, "bought"), gte(items.statusChangedAt, new Date(now.getTime() - RECENTLY_BOUGHT_MS))))
    .orderBy(desc(items.statusChangedAt))
    .all();
}

export function listPurchases(db: Db, itemId?: number) {
  const q = db.select().from(purchases);
  return (itemId === undefined ? q : q.where(eq(purchases.itemId, itemId))).orderBy(desc(purchases.boughtAt)).all();
}


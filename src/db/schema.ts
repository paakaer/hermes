import { sqliteTable, text, integer, index } from "drizzle-orm/sqlite-core";

/** Where an item stands: running low, out, or bought (done for now). */
export const ITEM_STATUSES = ["low", "out", "bought"] as const;
export type ItemStatus = (typeof ITEM_STATUSES)[number];

export const items = sqliteTable(
  "items",
  {
    id: integer("id").primaryKey({ autoIncrement: true }),
    name: text("name").notNull(),
    status: text("status", { enum: ITEM_STATUSES }).notNull(),
    addedByEmail: text("added_by_email").notNull(),
    addedByName: text("added_by_name").notNull(),
    createdAt: integer("created_at", { mode: "timestamp_ms" }).notNull(),
    statusChangedByName: text("status_changed_by_name").notNull(),
    statusChangedAt: integer("status_changed_at", { mode: "timestamp_ms" }).notNull(),
  },
  (t) => [index("items_status_idx").on(t.status)],
);

/**
 * One row per purchase, written every time an item is marked bought.
 * Nothing reads it yet; the "memory" step of the roadmap needs the history.
 */
export const purchases = sqliteTable(
  "purchases",
  {
    id: integer("id").primaryKey({ autoIncrement: true }),
    itemId: integer("item_id").references(() => items.id, { onDelete: "set null" }),
    itemName: text("item_name").notNull(),
    boughtByEmail: text("bought_by_email").notNull(),
    boughtByName: text("bought_by_name").notNull(),
    boughtAt: integer("bought_at", { mode: "timestamp_ms" }).notNull(),
  },
  (t) => [index("purchases_item_idx").on(t.itemId)],
);

export type Item = typeof items.$inferSelect;
export type Purchase = typeof purchases.$inferSelect;

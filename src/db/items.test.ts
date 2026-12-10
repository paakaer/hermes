import { beforeEach, describe, expect, it } from "vitest";
import { openDb, type Db } from "./client";
import { addItem, deleteItem, listNeeded, listPurchases, listRecentlyBought, RECENTLY_BOUGHT_MS, setStatus } from "./items";

const dad = { email: "dad@example.com", name: "Mario Rossi" };
const me = { email: "me@example.com", name: "Albert" };

let db: Db;
beforeEach(() => {
  db = openDb(":memory:");
});

describe("addItem", () => {
  it("records who added it and in which state", () => {
    const item = addItem(db, "  latte  intero ", "low", dad);
    expect(item).toMatchObject({ name: "latte intero", status: "low", addedByEmail: dad.email, addedByName: dad.name });
  });

  it("updates an existing item with the same name instead of duplicating it", () => {
    const first = addItem(db, "Latte", "low", dad);
    const again = addItem(db, "latte", "out", me);
    expect(again.id).toBe(first.id);
    expect(again.status).toBe("out");
    expect(listNeeded(db)).toHaveLength(1);
  });

  it("rejects empty names", () => {
    expect(() => addItem(db, "   ", "out", dad)).toThrow();
  });
});

describe("setStatus", () => {
  it("logs a purchase when an item is bought", () => {
    const item = addItem(db, "Pane", "out", me);
    setStatus(db, item.id, "bought", dad);
    const log = listPurchases(db, item.id);
    expect(log).toHaveLength(1);
    expect(log[0]).toMatchObject({ itemName: "Pane", boughtByEmail: dad.email });
    expect(listNeeded(db)).toHaveLength(0);
    expect(listRecentlyBought(db).map((i) => i.name)).toEqual(["Pane"]);
  });

  it("does not log a second purchase if already bought", () => {
    const item = addItem(db, "Pane", "out", me);
    setStatus(db, item.id, "bought", dad);
    setStatus(db, item.id, "bought", dad);
    expect(listPurchases(db)).toHaveLength(1);
  });

  it("credits whoever puts a bought item back on the list", () => {
    const item = addItem(db, "Caffè", "out", me);
    setStatus(db, item.id, "bought", dad);
    const back = setStatus(db, item.id, "low", dad)!;
    expect(back).toMatchObject({ status: "low", addedByName: dad.name });
    expect(listPurchases(db)).toHaveLength(1);
  });

  it("keeps the original adder when moving between low and out", () => {
    const item = addItem(db, "Olio", "low", me);
    const out = setStatus(db, item.id, "out", dad)!;
    expect(out).toMatchObject({ addedByName: me.name, statusChangedByName: dad.name });
  });

  it("returns undefined for a missing item", () => {
    expect(setStatus(db, 999, "bought", dad)).toBeUndefined();
  });
});

describe("lists", () => {
  it("puts out items before running-low items", () => {
    const t = new Date("2026-12-01T10:00:00Z");
    addItem(db, "Pasta", "out", dad, t);
    addItem(db, "Sale", "low", dad, new Date(t.getTime() + 1000));
    addItem(db, "Uova", "out", dad, new Date(t.getTime() + 2000));
    expect(listNeeded(db).map((i) => i.name)).toEqual(["Uova", "Pasta", "Sale"]);
  });

  it("hides bought items after a week but keeps their purchase", () => {
    const t = new Date("2026-12-01T10:00:00Z");
    const item = addItem(db, "Riso", "out", dad, t);
    setStatus(db, item.id, "bought", dad, t);
    expect(listRecentlyBought(db, new Date(t.getTime() + RECENTLY_BOUGHT_MS + 1))).toHaveLength(0);
    expect(listPurchases(db)).toHaveLength(1);
  });

  it("keeps purchase history when an item is deleted", () => {
    const item = addItem(db, "Riso", "out", dad);
    setStatus(db, item.id, "bought", dad);
    deleteItem(db, item.id);
    expect(listPurchases(db)[0]).toMatchObject({ itemId: null, itemName: "Riso" });
  });
});

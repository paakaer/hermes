"use server";

import { revalidatePath } from "next/cache";
import { getDb } from "@/db/client";
import * as itemsDb from "@/db/items";
import { requireUser } from "@/lib/session";
import { signOut } from "@/auth";

function readId(form: FormData): number {
  const id = Number(form.get("id"));
  if (!Number.isInteger(id) || id <= 0) throw new Error("Invalid item id");
  return id;
}

export async function addItemAction(form: FormData) {
  const user = await requireUser();
  const status = form.get("status");
  const name = String(form.get("name") ?? "");
  if ((status !== "low" && status !== "out") || !itemsDb.cleanName(name)) return;
  itemsDb.addItem(getDb(), name, status, user);
  revalidatePath("/");
}

export async function setStatusAction(form: FormData) {
  const user = await requireUser();
  const status = form.get("status");
  if (!itemsDb.isItemStatus(status)) throw new Error("Invalid status");
  itemsDb.setStatus(getDb(), readId(form), status, user);
  revalidatePath("/");
}

export async function deleteItemAction(form: FormData) {
  await requireUser();
  itemsDb.deleteItem(getDb(), readId(form));
  revalidatePath("/");
}

export async function signOutAction() {
  await signOut({ redirectTo: "/login" });
}

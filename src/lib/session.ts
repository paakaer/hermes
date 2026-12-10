import "server-only";
import { redirect } from "next/navigation";
import { connection } from "next/server";
import { auth } from "@/auth";
import { isAllowedEmail } from "@/lib/allowlist";
import type { Actor } from "@/db/items";

/**
 * The signed-in family member, or a redirect to the sign-in page.
 * The allowlist is checked on every request too, so removing an email from
 * HERMES_ALLOWED_EMAILS locks that person out without waiting for their session to expire.
 */
export async function requireUser(): Promise<Actor> {
  // Session reads are per request; say so before auth() touches crypto.
  await connection();
  const session = await auth();
  const email = session?.user?.email?.toLowerCase();
  if (!email || !isAllowedEmail(email)) redirect("/login");
  return { email, name: session?.user?.name?.trim() || email.split("@")[0] };
}

export function firstName(name: string): string {
  return name.split(" ")[0] || name;
}

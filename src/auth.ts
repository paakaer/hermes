import NextAuth from "next-auth";
import Google from "next-auth/providers/google";
import Credentials from "next-auth/providers/credentials";
import type { Provider } from "next-auth/providers";
import { devLoginEnabled, isAllowedEmail } from "@/lib/allowlist";

const providers: Provider[] = [Google];

if (devLoginEnabled()) {
  providers.push(
    Credentials({
      id: "dev",
      name: "Test sign-in",
      credentials: { email: { label: "Email", type: "email" } },
      authorize(credentials) {
        const email = String(credentials?.email ?? "").trim().toLowerCase();
        if (!isAllowedEmail(email)) return null;
        return { id: email, email, name: email.split("@")[0] };
      },
    }),
  );
}

export const { handlers, auth, signIn, signOut } = NextAuth({
  providers,
  session: { strategy: "jwt" },
  pages: { signIn: "/login", error: "/login" },
  callbacks: {
    // Turn away any Google account that isn't on the family list.
    signIn({ user, account, profile }) {
      if (account?.provider === "google" && profile?.email_verified === false) return false;
      return isAllowedEmail(user.email);
    },
  },
});

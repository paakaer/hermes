import { Suspense } from "react";
import { redirect } from "next/navigation";
import { connection } from "next/server";
import { AuthError } from "next-auth";
import { auth, signIn } from "@/auth";
import { devLoginEnabled, isAllowedEmail } from "@/lib/allowlist";

export const metadata = { title: "Accedi · Hermes" };

export default function LoginPage({ searchParams }: PageProps<"/login">) {
  return (
    <main className="page login">
      <h1>Hermes</h1>
      <p className="muted">La lista di casa.</p>
      <Suspense>
        <LoginForms searchParams={searchParams} />
      </Suspense>
    </main>
  );
}

async function LoginForms({ searchParams }: { searchParams: PageProps<"/login">["searchParams"] }) {
  await connection();
  const session = await auth();
  if (isAllowedEmail(session?.user?.email)) redirect("/");

  const { error } = await searchParams;
  return (
    <>
      {error && (
        <p className="error" role="alert">
          {error === "AccessDenied" || error === "CredentialsSignin"
            ? "Questo account non è nella lista della famiglia."
            : "Accesso non riuscito. Riprova."}
        </p>
      )}

      <form
        action={async () => {
          "use server";
          await signIn("google", { redirectTo: "/" });
        }}
      >
        <button type="submit" className="btn google">Accedi con Google</button>
      </form>

      {devLoginEnabled() && (
        <form
          className="dev-login"
          action={async (form: FormData) => {
            "use server";
            try {
              await signIn("dev", { email: String(form.get("email") ?? ""), redirectTo: "/" });
            } catch (e) {
              // signIn redirects by throwing; only a refused sign-in is an AuthError.
              if (e instanceof AuthError) redirect(`/login?error=${e.type}`);
              throw e;
            }
          }}
        >
          <p className="muted">Accesso di prova (solo sviluppo)</p>
          <input name="email" type="email" placeholder="email della lista" aria-label="Email" required />
          <button type="submit" className="btn small">Entra</button>
        </form>
      )}
    </>
  );
}

"use server";

import { cookies } from "next/headers";
import { redirect } from "next/navigation";

import { loginOperator } from "@/lib/admin-workflows";
import { ControlApiError, createControlApiClient } from "@/lib/control-api";
import { clearSessionCookies } from "@/lib/session";

const DEFAULT_REDIRECT_URI = process.env.WEB_LOGIN_REDIRECT_URI ?? "http://localhost:3000/login/callback";

export async function loginWithAuthCodeAction(formData: FormData) {
  const authCode = String(formData.get("auth_code") ?? "").trim();
  const nextPath = String(formData.get("next") ?? "/onboarding").trim();
  if (authCode === "") {
    redirect("/login?error=auth-code-required");
  }

  const cookieStore = await cookies();
  try {
    await loginOperator(
      {
        client: createControlApiClient(),
        cookieStore,
      },
      {
        authCode,
        redirectUri: DEFAULT_REDIRECT_URI,
      },
    );
  } catch (error) {
    if (error instanceof ControlApiError) {
      redirect(`/login?error=${encodeURIComponent(error.code.toLowerCase())}`);
    }
    redirect("/login?error=unexpected");
  }

  if (nextPath.startsWith("/")) {
    redirect(nextPath);
  }
  redirect("/onboarding");
}

export async function logoutAction() {
  const cookieStore = await cookies();
  clearSessionCookies(cookieStore);
  redirect("/login?logged_out=1");
}

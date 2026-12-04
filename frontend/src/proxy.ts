import { NextResponse } from "next/server";
import type { NextRequest } from "next/server";
import { ROUTES } from "@/lib/constants";

export function proxy(request: NextRequest) {
  const { pathname } = request.nextUrl;
  const hasToken = request.cookies.has("token");

  if (!hasToken && pathname !== ROUTES.login) {
    return NextResponse.redirect(new URL(ROUTES.login, request.url));
  }
  if (pathname === "/") {
    return NextResponse.redirect(new URL(ROUTES.profile, request.url));
  }
  return NextResponse.next();
}

export const config = {
  matcher: ["/((?!api|_next/static|_next/image|favicon.ico).*)"],
};

import { NextResponse } from "next/server";
import type { NextRequest } from "next/server";
import { AUTH_TOKEN_KEY } from "@/constants/auth";
import { PROTECTED_ROUTE_PREFIXES, PUBLIC_ROUTES, ROUTES } from "@/constants/routes";

function isProtectedPath(pathname: string): boolean {
  return PROTECTED_ROUTE_PREFIXES.some(
    (route) => pathname === route || pathname.startsWith(`${route}/`)
  );
}

export function middleware(request: NextRequest) {
  const token = request.cookies.get(AUTH_TOKEN_KEY)?.value;
  const { pathname } = request.nextUrl;

  if (pathname === ROUTES.login && token) {
    return NextResponse.redirect(new URL(ROUTES.tasks, request.url));
  }

  if (pathname === ROUTES.home) {
    return NextResponse.redirect(
      new URL(token ? ROUTES.tasks : ROUTES.login, request.url)
    );
  }

  if (isProtectedPath(pathname) && !token) {
    const loginUrl = new URL(ROUTES.login, request.url);
    loginUrl.searchParams.set("from", pathname);
    return NextResponse.redirect(loginUrl);
  }

  if (PUBLIC_ROUTES.includes(pathname as (typeof PUBLIC_ROUTES)[number])) {
    return NextResponse.next();
  }

  return NextResponse.next();
}

export const config = {
  matcher: ["/((?!_next/static|_next/image|favicon.ico|.*\\..*).*)"],
};

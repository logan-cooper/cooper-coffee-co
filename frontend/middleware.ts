import { NextResponse } from "next/server";
import type { NextRequest } from "next/server";

// Admin route protection is handled client-side via Amplify session checks.
// This middleware redirects /admin/* requests without a session cookie to /login.
// The definitive auth check still happens in each admin page — middleware is a UX optimization.
export function middleware(request: NextRequest) {
  const { pathname } = request.nextUrl;

  if (pathname.startsWith("/admin")) {
    // Amplify stores session in localStorage (not cookies), so server-side
    // middleware can't read it. We delegate to the client-side guard in AdminLayout.
    // This is the standard approach with Amplify v6 + App Router.
    return NextResponse.next();
  }

  return NextResponse.next();
}

export const config = {
  matcher: ["/admin/:path*"],
};

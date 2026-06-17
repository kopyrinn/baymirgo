import { NextResponse } from 'next/server';
import type { NextRequest } from 'next/server';
import { AUTH_CONFIG } from '@/constants';

// Public routes — accessible without auth
const publicRoutes = [
  '/welcome',
  '/auth/login',
  '/auth/register',
  '/auth/otp',
  '/auth/forgot-password',
  '/auth/reset-password',
  '/auth/verify-email',
  '/choose-role',
] as const;

export function middleware(request: NextRequest) {
  const { pathname } = request.nextUrl;

  // Skip for static assets and Next.js internals
  if (
    pathname.startsWith('/_next') ||
    pathname.startsWith('/api') ||
    pathname.includes('.')
  ) {
    return NextResponse.next();
  }

  const token =
    request.cookies.get(AUTH_CONFIG.tokenKey)?.value ||
    request.headers.get('authorization')?.replace('Bearer ', '');

  const isPublicRoute = publicRoutes.some(
    (route) => pathname === route || pathname.startsWith(route)
  );

  // No token + protected route → login
  if (!token && !isPublicRoute) {
    const loginUrl = new URL('/auth/login', request.url);
    loginUrl.searchParams.set('redirect', pathname);
    return NextResponse.redirect(loginUrl);
  }

  // Has token + trying to open auth pages → dashboard
  if (
    token &&
    (pathname.startsWith('/auth/login') || pathname.startsWith('/auth/register') || pathname === '/welcome' || pathname === '/choose-role')
  ) {
    return NextResponse.redirect(new URL('/dashboard', request.url));
  }

  return NextResponse.next();
}

export const config = {
  matcher: ['/((?!api|_next/static|_next/image|favicon.ico|.*\\.).*)'],
};

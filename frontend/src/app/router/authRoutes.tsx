import type { RouteObject } from 'react-router-dom';
import { GuestRoute } from './GuestRoute';
import { lazyPage } from './routeHelpers';

// Standalone auth pages (full-screen loader while auth check runs)
export const authRoutes: RouteObject[] = [
  {
    path: '/login',
    element: <GuestRoute>{lazyPage(() => import('@/features/auth/pages/LoginPage'))}</GuestRoute>,
  },
  {
    path: '/register',
    element: <GuestRoute>{lazyPage(() => import('@/features/auth/pages/RegisterPage'))}</GuestRoute>,
  },
  {
    path: '/register/google',
    element: <GuestRoute>{lazyPage(() => import('@/features/auth/pages/GoogleCompletePage'))}</GuestRoute>,
  },
  // Where Google's authorization server lands the browser after the account
  // chooser (see `GoogleSignInButton` and `GoogleCallbackPage`). Guest-only
  // like the rest: a visitor who already has a session has nothing to
  // exchange.
  {
    path: '/auth/google/callback',
    element: <GuestRoute>{lazyPage(() => import('@/features/auth/pages/GoogleCallbackPage'))}</GuestRoute>,
  },
  {
    path: '/verify-email-sent',
    element: lazyPage(() => import('@/features/auth/pages/VerifyEmailSentPage')),
  },
  {
    path: '/verify-email',
    element: lazyPage(() => import('@/features/auth/pages/VerifyEmailPage')),
  },
  // Public, token-authenticated — not wrapped in GuestRoute: the backend
  // revokes every session on confirmation, so a signed-in visitor who
  // clicks this link must land here too, not be bounced away by the guard.
  {
    path: '/confirm-email-change',
    element: lazyPage(() => import('@/features/auth/pages/ConfirmEmailChangePage')),
  },
  {
    path: '/forgot-password',
    element: lazyPage(() => import('@/features/auth/pages/ForgotPasswordPage')),
  },
  {
    path: '/reset-password',
    element: lazyPage(() => import('@/features/auth/pages/ResetPasswordPage')),
  },
];

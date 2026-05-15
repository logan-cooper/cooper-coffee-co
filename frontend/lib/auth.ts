import { Amplify } from "aws-amplify";
import {
  signIn as amplifySignIn,
  signOut as amplifySignOut,
  signUp as amplifySignUp,
  confirmSignUp as amplifyConfirmSignUp,
  getCurrentUser as amplifyGetCurrentUser,
  fetchAuthSession as amplifyFetchAuthSession,
} from "aws-amplify/auth";
import type {
  SignInInput,
  SignUpInput,
  ConfirmSignUpInput,
} from "aws-amplify/auth";

// LocalStack community edition does not support cognito-idp, so local dev
// runs with NEXT_PUBLIC_AUTH_MODE=stub and uses localStorage-backed auth.
// Prod deploys leave this unset and use real Cognito via Amplify.
const STUB_MODE = process.env.NEXT_PUBLIC_AUTH_MODE === "stub";

const USERS_KEY = "stub_auth_users_v1";
const SESSION_KEY = "stub_auth_session_v1";

export function configureAmplify() {
  if (STUB_MODE) return;
  Amplify.configure({
    Auth: {
      Cognito: {
        userPoolId: process.env.NEXT_PUBLIC_COGNITO_USER_POOL_ID!,
        userPoolClientId: process.env.NEXT_PUBLIC_COGNITO_CLIENT_ID!,
      },
    },
  });
}

type StubUser = { email: string; password: string; confirmed: boolean };
type StubSession = { email: string; sub: string; groups: string[]; idToken: string };

function readUsers(): Record<string, StubUser> {
  if (typeof window === "undefined") return {};
  try {
    return JSON.parse(localStorage.getItem(USERS_KEY) ?? "{}");
  } catch {
    return {};
  }
}

function writeUsers(users: Record<string, StubUser>) {
  localStorage.setItem(USERS_KEY, JSON.stringify(users));
}

function readSession(): StubSession | null {
  if (typeof window === "undefined") return null;
  try {
    return JSON.parse(localStorage.getItem(SESSION_KEY) ?? "null");
  } catch {
    return null;
  }
}

function writeSession(session: StubSession | null) {
  if (session) localStorage.setItem(SESSION_KEY, JSON.stringify(session));
  else localStorage.removeItem(SESSION_KEY);
}

function b64url(s: string): string {
  return btoa(s).replace(/=+$/, "").replace(/\+/g, "-").replace(/\//g, "_");
}

function fakeJwt(payload: object): string {
  return `${b64url(JSON.stringify({ alg: "none", typ: "JWT" }))}.${b64url(
    JSON.stringify(payload)
  )}.`;
}

export async function signUp(input: SignUpInput) {
  if (!STUB_MODE) return amplifySignUp(input);
  if (!input.password) throw new Error("Password is required.");
  const users = readUsers();
  if (users[input.username]) {
    throw new Error("An account with this email already exists.");
  }
  users[input.username] = {
    email: input.username,
    password: input.password,
    confirmed: false,
  };
  writeUsers(users);
  return {
    isSignUpComplete: false,
    userId: input.username,
    nextStep: { signUpStep: "CONFIRM_SIGN_UP" as const },
  };
}

export async function confirmSignUp(input: ConfirmSignUpInput) {
  if (!STUB_MODE) return amplifyConfirmSignUp(input);
  if (!/^\d{6}$/.test(input.confirmationCode)) {
    throw new Error("Verification code must be 6 digits.");
  }
  const users = readUsers();
  if (!users[input.username]) throw new Error("User not found.");
  users[input.username].confirmed = true;
  writeUsers(users);
  return {
    isSignUpComplete: true,
    nextStep: { signUpStep: "DONE" as const },
  };
}

export async function signIn(input: SignInInput) {
  if (!STUB_MODE) return amplifySignIn(input);
  if (!input.password) throw new Error("Password is required.");
  const users = readUsers();
  const user = users[input.username];
  if (!user) throw new Error("User does not exist.");
  if (!user.confirmed) throw new Error("Account not confirmed. Verify your email first.");
  if (user.password !== input.password) throw new Error("Incorrect email or password.");

  const sub = b64url(user.email);
  const groups = user.email.toLowerCase().includes("admin") ? ["admins"] : [];
  const session: StubSession = {
    email: user.email,
    sub,
    groups,
    idToken: fakeJwt({
      sub,
      email: user.email,
      "cognito:groups": groups,
      exp: Math.floor(Date.now() / 1000) + 86400,
      iss: "stub",
    }),
  };
  writeSession(session);
  return { isSignedIn: true, nextStep: { signInStep: "DONE" as const } };
}

export async function signOut() {
  if (!STUB_MODE) return amplifySignOut();
  writeSession(null);
}

export async function getIdToken(): Promise<string | null> {
  if (STUB_MODE) return readSession()?.idToken ?? null;
  try {
    const session = await amplifyFetchAuthSession();
    return session.tokens?.idToken?.toString() ?? null;
  } catch {
    return null;
  }
}

export async function getAuthUser() {
  if (STUB_MODE) {
    const s = readSession();
    return s
      ? { username: s.email, userId: s.sub, signInDetails: { loginId: s.email } }
      : null;
  }
  try {
    return await amplifyGetCurrentUser();
  } catch {
    return null;
  }
}

export async function isAdmin(): Promise<boolean> {
  if (STUB_MODE) return readSession()?.groups.includes("admins") ?? false;
  try {
    const session = await amplifyFetchAuthSession();
    const groups =
      (session.tokens?.idToken?.payload["cognito:groups"] as string[]) ?? [];
    return groups.includes("admins");
  } catch {
    return false;
  }
}

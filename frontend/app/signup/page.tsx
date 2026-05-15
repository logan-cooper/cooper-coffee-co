"use client";

import { useState } from "react";
import Link from "next/link";
import Image from "next/image";
import { useRouter } from "next/navigation";
import { signUp, configureAmplify } from "@/lib/auth";

configureAmplify();

export default function SignupPage() {
  const router = useRouter();
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(false);

  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault();
    setError("");
    setLoading(true);

    try {
      await signUp({ username: email, password, options: { userAttributes: { email } } });
      router.push(`/verify?email=${encodeURIComponent(email)}`);
    } catch (err: unknown) {
      setError(err instanceof Error ? err.message : "Sign up failed. Please try again.");
    } finally {
      setLoading(false);
    }
  }

  return (
    <div className="min-h-screen flex items-center justify-center bg-espresso-50 px-4">
      <div className="w-full max-w-md bg-white rounded-2xl shadow-sm p-8 space-y-6">
        <div className="text-center space-y-3">
          <Link href="/" className="flex justify-center">
            <Image src="/logo.png" alt="Cooper Coffee Co." width={140} height={140} className="object-contain" priority />
          </Link>
          <p className="text-espresso-500 text-sm uppercase tracking-widest font-medium">Create your account</p>
        </div>

        <form onSubmit={handleSubmit} className="space-y-4">
          <div>
            <label className="block text-sm font-medium text-espresso-700 mb-1">Email</label>
            <input
              type="email"
              value={email}
              onChange={(e) => setEmail(e.target.value)}
              required
              autoComplete="email"
              className="w-full border border-espresso-200 rounded-lg px-4 py-2.5 focus:outline-none focus:ring-2 focus:ring-espresso-400"
            />
          </div>

          <div>
            <label className="block text-sm font-medium text-espresso-700 mb-1">Password</label>
            <input
              type="password"
              value={password}
              onChange={(e) => setPassword(e.target.value)}
              required
              minLength={8}
              autoComplete="new-password"
              className="w-full border border-espresso-200 rounded-lg px-4 py-2.5 focus:outline-none focus:ring-2 focus:ring-espresso-400"
            />
            <p className="text-xs text-espresso-400 mt-1">Minimum 8 characters with uppercase, lowercase, and number.</p>
          </div>

          {error && (
            <p className="text-sm text-red-600 bg-red-50 border border-red-200 rounded-lg px-4 py-2">
              {error}
            </p>
          )}

          <button
            type="submit"
            disabled={loading}
            className="w-full bg-espresso-800 hover:bg-espresso-700 disabled:opacity-50 text-white py-3 rounded-full font-medium transition-colors"
          >
            {loading ? "Creating account…" : "Create account"}
          </button>
        </form>

        <p className="text-center text-sm text-espresso-500">
          Already have an account?{" "}
          <Link href="/login" className="text-espresso-800 hover:underline font-medium">Sign in</Link>
        </p>
      </div>
    </div>
  );
}

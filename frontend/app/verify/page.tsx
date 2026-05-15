"use client";

import { useState, Suspense } from "react";
import Link from "next/link";
import Image from "next/image";
import { useRouter, useSearchParams } from "next/navigation";
import { confirmSignUp, configureAmplify } from "@/lib/auth";

configureAmplify();

function VerifyForm() {
  const router = useRouter();
  const params = useSearchParams();
  const email = params.get("email") ?? "";

  const [code, setCode] = useState("");
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(false);

  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault();
    setError("");
    setLoading(true);

    try {
      await confirmSignUp({ username: email, confirmationCode: code });
      router.push("/login?verified=1");
    } catch (err: unknown) {
      setError(err instanceof Error ? err.message : "Verification failed. Please try again.");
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
          <p className="text-espresso-500 text-sm uppercase tracking-widest font-medium">
            Check your email for a verification code
          </p>
          {email && (
            <p className="text-espresso-400 text-xs">Sent to {email}</p>
          )}
        </div>

        <form onSubmit={handleSubmit} className="space-y-4">
          <div>
            <label className="block text-sm font-medium text-espresso-700 mb-1">
              Verification code
            </label>
            <input
              type="text"
              value={code}
              onChange={(e) => setCode(e.target.value)}
              required
              inputMode="numeric"
              pattern="[0-9]{6}"
              maxLength={6}
              className="w-full border border-espresso-200 rounded-lg px-4 py-2.5 text-center text-2xl tracking-widest focus:outline-none focus:ring-2 focus:ring-espresso-400"
            />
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
            {loading ? "Verifying…" : "Verify email"}
          </button>
        </form>
      </div>
    </div>
  );
}

export default function VerifyPage() {
  return (
    <Suspense>
      <VerifyForm />
    </Suspense>
  );
}

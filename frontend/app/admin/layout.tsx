"use client";

import { useEffect, useState } from "react";
import { useRouter } from "next/navigation";
import Link from "next/link";
import Image from "next/image";
import { getAuthUser, isAdmin, signOut, configureAmplify } from "@/lib/auth";

configureAmplify();

export default function AdminLayout({ children }: { children: React.ReactNode }) {
  const router = useRouter();
  const [checking, setChecking] = useState(true);

  useEffect(() => {
    async function check() {
      const user = await getAuthUser();
      if (!user) {
        router.replace("/login");
        return;
      }
      const admin = await isAdmin();
      if (!admin) {
        router.replace("/");
        return;
      }
      setChecking(false);
    }
    check();
  }, [router]);

  async function handleSignOut() {
    await signOut();
    router.push("/login");
  }

  if (checking) {
    return (
      <div className="min-h-screen flex items-center justify-center bg-espresso-50">
        <p className="text-espresso-400">Checking permissions…</p>
      </div>
    );
  }

  return (
    <div className="min-h-screen bg-espresso-50">
      <header className="bg-white shadow-md">
        {/* Admin-mode signal stripe */}
        <div className="bg-espresso-900 text-white text-center py-1.5 text-xs uppercase tracking-[0.25em] font-semibold">
          Admin Console
        </div>
        <div className="max-w-6xl mx-auto px-6 h-32 flex items-center justify-between border-b-4 border-espresso-700">
          <div className="flex items-center gap-8">
            <Link href="/" className="flex items-center transition-transform hover:scale-105">
              <Image
                src="/logo.png"
                alt="Cooper Coffee Co."
                width={120}
                height={120}
                className="object-contain"
                priority
              />
            </Link>
            <Link
              href="/admin/products"
              className="text-sm font-semibold uppercase tracking-wide text-espresso-900 hover:text-espresso-600 transition-colors"
            >
              Products
            </Link>
          </div>
          <button
            onClick={handleSignOut}
            className="text-sm font-semibold uppercase tracking-wide text-espresso-900 hover:text-espresso-600 transition-colors"
          >
            Sign out
          </button>
        </div>
      </header>
      <main className="max-w-6xl mx-auto px-4 py-8">{children}</main>
    </div>
  );
}

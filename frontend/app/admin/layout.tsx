"use client";

import { useEffect, useState } from "react";
import { useRouter } from "next/navigation";
import Link from "next/link";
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
      <nav className="bg-espresso-900 text-espresso-100">
        <div className="max-w-6xl mx-auto px-4 h-14 flex items-center justify-between">
          <div className="flex items-center gap-6 text-sm">
            <Link href="/" className="font-serif font-semibold text-white hover:text-espresso-200 transition-colors">
              Cooper Coffee Co.
            </Link>
            <span className="text-espresso-500">|</span>
            <Link href="/admin/products" className="hover:text-white transition-colors">
              Products
            </Link>
          </div>
          <button
            onClick={handleSignOut}
            className="text-sm text-espresso-400 hover:text-white transition-colors"
          >
            Sign out
          </button>
        </div>
      </nav>
      <main className="max-w-6xl mx-auto px-4 py-8">{children}</main>
    </div>
  );
}

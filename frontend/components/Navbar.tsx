"use client";

import Link from "next/link";
import { useEffect, useState } from "react";
import { getAuthUser, signOut, isAdmin } from "@/lib/auth";

export default function Navbar() {
  const [user, setUser] = useState<{ username: string } | null>(null);
  const [admin, setAdmin] = useState(false);

  useEffect(() => {
    getAuthUser().then((u) => {
      setUser(u);
      if (u) isAdmin().then(setAdmin);
    });
  }, []);

  async function handleSignOut() {
    await signOut();
    setUser(null);
    setAdmin(false);
    window.location.href = "/";
  }

  return (
    <nav className="border-b border-espresso-200 bg-white">
      <div className="max-w-6xl mx-auto px-4 h-16 flex items-center justify-between">
        <Link href="/" className="font-serif text-xl font-bold text-espresso-900">
          Cooper Coffee Co.
        </Link>

        <div className="flex items-center gap-6 text-sm">
          <Link href="/products" className="text-espresso-600 hover:text-espresso-900 transition-colors">
            Shop
          </Link>
          {admin && (
            <Link href="/admin/products" className="text-espresso-600 hover:text-espresso-900 transition-colors">
              Admin
            </Link>
          )}
          {user ? (
            <button
              onClick={handleSignOut}
              className="text-espresso-600 hover:text-espresso-900 transition-colors"
            >
              Sign out
            </button>
          ) : (
            <Link href="/login" className="bg-espresso-800 text-white px-4 py-2 rounded-full hover:bg-espresso-700 transition-colors">
              Sign in
            </Link>
          )}
        </div>
      </div>
    </nav>
  );
}

"use client";

import Link from "next/link";
import Image from "next/image";
import { useEffect, useState } from "react";
import { getAuthUser, signOut, isAdmin } from "@/lib/auth";
import { useCart, cartCount } from "@/lib/cart";

export default function Navbar() {
  const [user, setUser] = useState<{ username: string } | null>(null);
  const [admin, setAdmin] = useState(false);
  const itemCount = cartCount(useCart());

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
    <header className="bg-white shadow-sm border-b-4 border-espresso-700">
      <div className="max-w-6xl mx-auto px-6 h-32 flex items-center justify-between">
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

        <nav className="flex items-center gap-8 text-base font-semibold tracking-wide">
          <Link
            href="/products"
            className="text-espresso-900 hover:text-espresso-600 transition-colors uppercase text-sm"
          >
            Shop
          </Link>
          <Link
            href="/cart"
            className="relative text-espresso-900 hover:text-espresso-600 transition-colors uppercase text-sm"
          >
            Cart
            {itemCount > 0 && (
              <span className="absolute -top-2 -right-4 bg-espresso-700 text-white text-xs rounded-full min-w-5 h-5 px-1 flex items-center justify-center">
                {itemCount}
              </span>
            )}
          </Link>
          {admin && (
            <Link
              href="/admin/products"
              className="text-espresso-900 hover:text-espresso-600 transition-colors uppercase text-sm"
            >
              Admin
            </Link>
          )}
          {user ? (
            <button
              onClick={handleSignOut}
              className="text-espresso-900 hover:text-espresso-600 transition-colors uppercase text-sm"
            >
              Sign out
            </button>
          ) : (
            <Link
              href="/login"
              className="bg-espresso-700 text-white px-6 py-2.5 rounded-full hover:bg-espresso-600 transition-all shadow-md hover:shadow-lg uppercase text-sm tracking-wide"
            >
              Sign in
            </Link>
          )}
        </nav>
      </div>
    </header>
  );
}

"use client";

import { useRef, useState } from "react";
import Image from "next/image";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { APIError, createOrder, formatPrice, Order } from "@/lib/api";
import {
  useCart,
  cartSubtotalCents,
  setQuantity,
  removeFromCart,
  clearCart,
} from "@/lib/cart";

/**
 * Checkout keeps one idempotency key per payment attempt: retries after a
 * network error or a double-click resend the same key, so the backend returns
 * the original order instead of charging twice. Editing the cart invalidates
 * the key (the fingerprint changes), because a different cart is a different
 * purchase.
 */
export default function CartPage() {
  const router = useRouter();
  const cart = useCart();
  const checkoutRef = useRef<{ key: string; fingerprint: string } | null>(null);
  const [pending, setPending] = useState(false);
  const [placedOrder, setPlacedOrder] = useState<Order | null>(null);
  const [error, setError] = useState<string | null>(null);

  const subtotal = cartSubtotalCents(cart);

  async function handleCheckout() {
    if (pending || cart.length === 0) return;
    setPending(true);
    setError(null);

    const items = cart.map(({ product_id, quantity }) => ({ product_id, quantity }));
    const fingerprint = JSON.stringify(items);
    if (checkoutRef.current?.fingerprint !== fingerprint) {
      checkoutRef.current = { key: crypto.randomUUID(), fingerprint };
    }

    try {
      const order = await createOrder({ items }, checkoutRef.current.key);
      checkoutRef.current = null;
      clearCart();
      setPlacedOrder(order);
    } catch (err) {
      if (err instanceof APIError && err.status === 401) {
        router.push("/login");
        return;
      }
      if (err instanceof APIError && err.code === "INSUFFICIENT_STOCK") {
        setError(
          "One of the coffees in your cart no longer has enough stock. Adjust the quantities and try again.",
        );
      } else if (err instanceof APIError && err.code === "IDEMPOTENCY_KEY_REUSED") {
        // Defensive: shouldn't happen since cart edits mint a fresh key.
        checkoutRef.current = null;
        setError("Something went out of sync — please try again.");
      } else {
        setError("Something went wrong. Your card was not charged twice — try again.");
      }
    } finally {
      setPending(false);
    }
  }

  if (placedOrder) {
    return (
      <div className="max-w-2xl mx-auto px-4 py-24 text-center space-y-6">
        <h1 className="font-serif text-4xl font-bold text-espresso-900">Order placed! ☕</h1>
        <p className="text-espresso-600">
          Thanks for your order of {formatPrice(placedOrder.total_cents)}. Your beans will be
          roasted to order and shipped within 2 business days.
        </p>
        <p className="text-xs text-espresso-400">Order reference: {placedOrder.id}</p>
        <Link
          href="/products"
          className="inline-block bg-espresso-800 hover:bg-espresso-700 text-white px-8 py-3 rounded-full font-medium transition-colors"
        >
          Keep shopping
        </Link>
      </div>
    );
  }

  if (cart.length === 0) {
    return (
      <div className="max-w-2xl mx-auto px-4 py-24 text-center space-y-6">
        <h1 className="font-serif text-4xl font-bold text-espresso-900">Your cart is empty</h1>
        <p className="text-espresso-600">Find a coffee worth slowing down for.</p>
        <Link
          href="/products"
          className="inline-block bg-espresso-800 hover:bg-espresso-700 text-white px-8 py-3 rounded-full font-medium transition-colors"
        >
          Shop the catalog
        </Link>
      </div>
    );
  }

  return (
    <div className="max-w-3xl mx-auto px-4 py-12">
      <h1 className="font-serif text-3xl font-semibold text-espresso-900 mb-8">Your cart</h1>

      <ul className="divide-y divide-espresso-100">
        {cart.map((item) => (
          <li key={item.product_id} className="py-6 flex items-center gap-4">
            <div className="relative w-20 h-20 rounded-xl overflow-hidden bg-espresso-100 shrink-0">
              {item.image_url && (
                <Image
                  src={item.image_url}
                  alt={item.name}
                  fill
                  className="object-cover"
                  sizes="80px"
                />
              )}
            </div>

            <div className="flex-1 min-w-0">
              <Link
                href={`/products/${item.slug}`}
                className="font-medium text-espresso-900 hover:text-espresso-600 transition-colors"
              >
                {item.name}
              </Link>
              <p className="text-sm text-espresso-500">
                {formatPrice(item.price_cents)} / 12oz bag
              </p>
            </div>

            <div className="flex items-center border border-espresso-300 rounded-full">
              <button
                onClick={() => setQuantity(item.product_id, item.quantity - 1)}
                aria-label={`Decrease ${item.name} quantity`}
                className="px-3 py-2 text-espresso-800 hover:text-espresso-600 transition-colors"
              >
                −
              </button>
              <span className="w-8 text-center text-sm font-medium text-espresso-900">
                {item.quantity}
              </span>
              <button
                onClick={() => setQuantity(item.product_id, item.quantity + 1)}
                aria-label={`Increase ${item.name} quantity`}
                className="px-3 py-2 text-espresso-800 hover:text-espresso-600 transition-colors"
              >
                +
              </button>
            </div>

            <span className="w-20 text-right font-medium text-espresso-900">
              {formatPrice(item.price_cents * item.quantity)}
            </span>

            <button
              onClick={() => removeFromCart(item.product_id)}
              aria-label={`Remove ${item.name} from cart`}
              className="text-espresso-400 hover:text-red-500 transition-colors p-1"
            >
              ✕
            </button>
          </li>
        ))}
      </ul>

      <div className="border-t border-espresso-200 mt-2 pt-6 space-y-4">
        <div className="flex justify-between text-lg">
          <span className="text-espresso-600">Subtotal</span>
          <span className="font-bold text-espresso-900">{formatPrice(subtotal)}</span>
        </div>
        <p className="text-xs text-espresso-400">
          Final total is confirmed at checkout from current prices.
        </p>

        <button
          onClick={handleCheckout}
          disabled={pending}
          className="w-full bg-espresso-800 hover:bg-espresso-700 disabled:opacity-60 disabled:cursor-not-allowed text-white py-4 rounded-full font-medium text-lg transition-colors"
        >
          {pending ? "Placing order…" : "Place order"}
        </button>
        {error && <p className="text-red-500 text-sm text-center">{error}</p>}
      </div>
    </div>
  );
}

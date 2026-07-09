"use client";

import { useState } from "react";
import Link from "next/link";
import type { Product } from "@/lib/api";
import { addToCart } from "@/lib/cart";

interface Props {
  product: Product;
}

export default function AddToCartButton({ product }: Props) {
  const [quantity, setQuantityState] = useState(1);
  const [added, setAdded] = useState(false);

  const maxQuantity = Math.min(product.stock_quantity, 100);

  function step(delta: number) {
    setQuantityState((q) => Math.min(Math.max(q + delta, 1), maxQuantity));
  }

  function handleAdd() {
    addToCart(product, quantity);
    setAdded(true);
    setTimeout(() => setAdded(false), 2500);
  }

  return (
    <div className="space-y-3">
      <div className="flex items-center gap-4">
        <div className="flex items-center border border-espresso-300 rounded-full">
          <button
            onClick={() => step(-1)}
            disabled={quantity <= 1}
            aria-label="Decrease quantity"
            className="px-4 py-3 text-espresso-800 disabled:opacity-40 hover:text-espresso-600 transition-colors text-lg"
          >
            −
          </button>
          <span className="w-8 text-center font-medium text-espresso-900">{quantity}</span>
          <button
            onClick={() => step(1)}
            disabled={quantity >= maxQuantity}
            aria-label="Increase quantity"
            className="px-4 py-3 text-espresso-800 disabled:opacity-40 hover:text-espresso-600 transition-colors text-lg"
          >
            +
          </button>
        </div>

        <button
          onClick={handleAdd}
          className="flex-1 bg-espresso-800 hover:bg-espresso-700 text-white py-4 rounded-full font-medium text-lg transition-colors"
        >
          Add to cart
        </button>
      </div>

      {added && (
        <p className="text-sm text-green-700 text-center">
          Added to cart ✓{" "}
          <Link href="/cart" className="underline hover:text-green-800">
            View cart
          </Link>
        </p>
      )}
    </div>
  );
}

"use client";

import { useSyncExternalStore } from "react";
import type { Product } from "./api";

const CART_KEY = "cart_v1";
const MAX_QUANTITY_PER_ITEM = 100;

// Snapshot of the product at add-to-cart time. Price and name are for
// display only — the backend re-reads live prices when the order is placed.
export interface CartItem {
  product_id: string;
  slug: string;
  name: string;
  price_cents: number;
  image_url?: string;
  quantity: number;
}

// Module-level store synced to localStorage, exposed via useSyncExternalStore
// so every component using useCart re-renders together on any change.
let items: CartItem[] = [];
let loaded = false;
const listeners = new Set<() => void>();

function load(): CartItem[] {
  try {
    return JSON.parse(localStorage.getItem(CART_KEY) ?? "[]");
  } catch {
    return [];
  }
}

function ensureLoaded() {
  if (loaded || typeof window === "undefined") return;
  items = load();
  loaded = true;
  // Keep tabs in sync: another tab writing the cart updates this one too.
  window.addEventListener("storage", (e) => {
    if (e.key === CART_KEY) {
      items = load();
      emit();
    }
  });
}

function emit() {
  listeners.forEach((l) => l());
}

function write(next: CartItem[]) {
  items = next;
  localStorage.setItem(CART_KEY, JSON.stringify(next));
  emit();
}

function subscribe(listener: () => void) {
  ensureLoaded();
  listeners.add(listener);
  return () => listeners.delete(listener);
}

function getSnapshot(): CartItem[] {
  ensureLoaded();
  return items;
}

const EMPTY: CartItem[] = [];
function getServerSnapshot(): CartItem[] {
  return EMPTY;
}

export function useCart(): CartItem[] {
  return useSyncExternalStore(subscribe, getSnapshot, getServerSnapshot);
}

export function cartCount(cart: CartItem[]): number {
  return cart.reduce((sum, item) => sum + item.quantity, 0);
}

export function cartSubtotalCents(cart: CartItem[]): number {
  return cart.reduce((sum, item) => sum + item.price_cents * item.quantity, 0);
}

export function addToCart(product: Product, quantity: number) {
  ensureLoaded();
  const existing = items.find((i) => i.product_id === product.id);
  if (existing) {
    setQuantity(product.id, existing.quantity + quantity);
    return;
  }
  write([
    ...items,
    {
      product_id: product.id,
      slug: product.slug,
      name: product.name,
      price_cents: product.price_cents,
      image_url: product.image_url,
      quantity: Math.min(quantity, MAX_QUANTITY_PER_ITEM),
    },
  ]);
}

export function setQuantity(productId: string, quantity: number) {
  ensureLoaded();
  if (quantity <= 0) {
    removeFromCart(productId);
    return;
  }
  const clamped = Math.min(quantity, MAX_QUANTITY_PER_ITEM);
  write(items.map((i) => (i.product_id === productId ? { ...i, quantity: clamped } : i)));
}

export function removeFromCart(productId: string) {
  ensureLoaded();
  write(items.filter((i) => i.product_id !== productId));
}

export function clearCart() {
  ensureLoaded();
  write([]);
}

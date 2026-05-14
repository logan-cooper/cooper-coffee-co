"use client";

import { useState } from "react";
import { useRouter } from "next/navigation";
import Link from "next/link";
import { createProduct, RoastLevel } from "@/lib/api";

export default function NewProductPage() {
  const router = useRouter();
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState("");

  const [form, setForm] = useState({
    name: "",
    slug: "",
    origin: "",
    roast_level: "medium" as RoastLevel,
    description: "",
    price_cents: "",
    stock_quantity: "0",
    is_featured: false,
  });

  function set(field: string, value: string | boolean) {
    setForm((prev) => ({ ...prev, [field]: value }));
  }

  function autoSlug(name: string) {
    return name.toLowerCase().replace(/[^a-z0-9]+/g, "-").replace(/^-|-$/g, "");
  }

  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault();
    setError("");
    setLoading(true);

    const priceCents = Math.round(parseFloat(form.price_cents) * 100);
    if (isNaN(priceCents) || priceCents <= 0) {
      setError("Please enter a valid price.");
      setLoading(false);
      return;
    }

    try {
      const product = await createProduct({
        name: form.name,
        slug: form.slug || autoSlug(form.name),
        origin: form.origin,
        roast_level: form.roast_level,
        description: form.description || undefined,
        price_cents: priceCents,
        stock_quantity: parseInt(form.stock_quantity, 10) || 0,
        is_featured: form.is_featured,
      });
      router.push(`/admin/products/${product.id}/edit`);
    } catch (err: unknown) {
      setError(err instanceof Error ? err.message : "Failed to create product.");
    } finally {
      setLoading(false);
    }
  }

  return (
    <div className="max-w-2xl space-y-6">
      <div className="flex items-center gap-4">
        <Link href="/admin/products" className="text-espresso-500 hover:text-espresso-800 text-sm transition-colors">
          ← Products
        </Link>
        <h1 className="font-serif text-2xl font-semibold text-espresso-900">New product</h1>
      </div>

      <form onSubmit={handleSubmit} className="bg-white rounded-xl shadow-sm p-6 space-y-5">
        <Field label="Name" required>
          <input
            type="text"
            value={form.name}
            onChange={(e) => { set("name", e.target.value); if (!form.slug) set("slug", autoSlug(e.target.value)); }}
            required
            className="w-full border border-espresso-200 rounded-lg px-4 py-2.5 focus:outline-none focus:ring-2 focus:ring-espresso-400"
          />
        </Field>

        <Field label="Slug (URL identifier)" required>
          <input
            type="text"
            value={form.slug}
            onChange={(e) => set("slug", e.target.value)}
            required
            pattern="^[a-z0-9]+(?:-[a-z0-9]+)*$"
            className="w-full border border-espresso-200 rounded-lg px-4 py-2.5 focus:outline-none focus:ring-2 focus:ring-espresso-400 font-mono text-sm"
          />
        </Field>

        <Field label="Origin" required>
          <input type="text" value={form.origin} onChange={(e) => set("origin", e.target.value)} required className="w-full border border-espresso-200 rounded-lg px-4 py-2.5 focus:outline-none focus:ring-2 focus:ring-espresso-400" />
        </Field>

        <Field label="Roast level" required>
          <select
            value={form.roast_level}
            onChange={(e) => set("roast_level", e.target.value)}
            className="w-full border border-espresso-200 rounded-lg px-4 py-2.5 focus:outline-none focus:ring-2 focus:ring-espresso-400"
          >
            <option value="light">Light</option>
            <option value="medium">Medium</option>
            <option value="dark">Dark</option>
          </select>
        </Field>

        <Field label="Description">
          <textarea
            value={form.description}
            onChange={(e) => set("description", e.target.value)}
            rows={3}
            className="w-full border border-espresso-200 rounded-lg px-4 py-2.5 focus:outline-none focus:ring-2 focus:ring-espresso-400 resize-none"
          />
        </Field>

        <div className="grid grid-cols-2 gap-4">
          <Field label="Price (USD)" required>
            <div className="relative">
              <span className="absolute left-3 top-1/2 -translate-y-1/2 text-espresso-400">$</span>
              <input
                type="number"
                step="0.01"
                min="0.01"
                value={form.price_cents}
                onChange={(e) => set("price_cents", e.target.value)}
                required
                className="w-full border border-espresso-200 rounded-lg px-4 py-2.5 focus:outline-none focus:ring-2 focus:ring-espresso-400 pl-7"
              />
            </div>
          </Field>

          <Field label="Stock quantity" required>
            <input
              type="number"
              min="0"
              value={form.stock_quantity}
              onChange={(e) => set("stock_quantity", e.target.value)}
              required
              className="w-full border border-espresso-200 rounded-lg px-4 py-2.5 focus:outline-none focus:ring-2 focus:ring-espresso-400"
            />
          </Field>
        </div>

        <label className="flex items-center gap-3 cursor-pointer">
          <input
            type="checkbox"
            checked={form.is_featured}
            onChange={(e) => set("is_featured", e.target.checked)}
            className="rounded"
          />
          <span className="text-sm text-espresso-700">Featured on home page</span>
        </label>

        {error && (
          <p className="text-sm text-red-600 bg-red-50 border border-red-200 rounded-lg px-4 py-2">{error}</p>
        )}

        <div className="flex gap-3 pt-2">
          <button
            type="submit"
            disabled={loading}
            className="bg-espresso-800 hover:bg-espresso-700 disabled:opacity-50 text-white px-6 py-2.5 rounded-lg text-sm font-medium transition-colors"
          >
            {loading ? "Creating…" : "Create product"}
          </button>
          <Link
            href="/admin/products"
            className="px-6 py-2.5 rounded-lg text-sm font-medium text-espresso-600 hover:bg-espresso-100 transition-colors"
          >
            Cancel
          </Link>
        </div>
      </form>
    </div>
  );
}

function Field({ label, required, children }: { label: string; required?: boolean; children: React.ReactNode }) {
  return (
    <div>
      <label className="block text-sm font-medium text-espresso-700 mb-1">
        {label}{required && <span className="text-red-500 ml-0.5">*</span>}
      </label>
      {children}
    </div>
  );
}

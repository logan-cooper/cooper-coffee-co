"use client";

import { useEffect, useState } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { getProduct, updateProduct, Product, RoastLevel } from "@/lib/api";
import ImageUploader from "@/components/ImageUploader";

interface Props {
  params: { id: string };
}

export default function EditProductPage({ params }: Props) {
  const router = useRouter();
  const [product, setProduct] = useState<Product | null>(null);
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState("");
  const [saved, setSaved] = useState(false);

  const [form, setForm] = useState({
    name: "",
    slug: "",
    origin: "",
    roast_level: "medium" as RoastLevel,
    description: "",
    price_dollars: "",
    stock_quantity: "0",
    is_featured: false,
  });

  useEffect(() => {
    getProduct(params.id).then((p) => {
      setProduct(p);
      setForm({
        name: p.name,
        slug: p.slug,
        origin: p.origin,
        roast_level: p.roast_level,
        description: p.description ?? "",
        price_dollars: (p.price_cents / 100).toFixed(2),
        stock_quantity: String(p.stock_quantity),
        is_featured: p.is_featured,
      });
      setLoading(false);
    }).catch(() => {
      setError("Product not found.");
      setLoading(false);
    });
  }, [params.id]);

  function set(field: string, value: string | boolean) {
    setForm((prev) => ({ ...prev, [field]: value }));
    setSaved(false);
  }

  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault();
    setError("");
    setSaving(true);

    const priceCents = Math.round(parseFloat(form.price_dollars) * 100);
    if (isNaN(priceCents) || priceCents <= 0) {
      setError("Please enter a valid price.");
      setSaving(false);
      return;
    }

    try {
      const updated = await updateProduct(params.id, {
        name: form.name,
        slug: form.slug,
        origin: form.origin,
        roast_level: form.roast_level,
        description: form.description || undefined,
        price_cents: priceCents,
        stock_quantity: parseInt(form.stock_quantity, 10) || 0,
        is_featured: form.is_featured,
      });
      setProduct(updated);
      setSaved(true);
    } catch (err: unknown) {
      setError(err instanceof Error ? err.message : "Failed to save.");
    } finally {
      setSaving(false);
    }
  }

  if (loading) return <p className="text-espresso-400">Loading…</p>;
  if (!product) return <p className="text-red-500">{error}</p>;

  return (
    <div className="max-w-2xl space-y-6">
      <div className="flex items-center gap-4">
        <Link href="/admin/products" className="text-espresso-500 hover:text-espresso-800 text-sm transition-colors">
          ← Products
        </Link>
        <h1 className="font-serif text-2xl font-semibold text-espresso-900">Edit product</h1>
      </div>

      {/* Image upload */}
      <div className="bg-white rounded-xl shadow-sm p-6 space-y-3">
        <h2 className="font-medium text-espresso-800">Product image</h2>
        <ImageUploader
          productId={product.id}
          currentImageUrl={product.image_url}
          onUploadComplete={(url) => setProduct((p) => p ? { ...p, image_url: url } : p)}
        />
      </div>

      {/* Product details form */}
      <form onSubmit={handleSubmit} className="bg-white rounded-xl shadow-sm p-6 space-y-5">
        <Field label="Name" required>
          <input type="text" value={form.name} onChange={(e) => set("name", e.target.value)} required className={inputClass} />
        </Field>

        <Field label="Slug" required>
          <input type="text" value={form.slug} onChange={(e) => set("slug", e.target.value)} required className={`${inputClass} font-mono text-sm`} />
        </Field>

        <Field label="Origin" required>
          <input type="text" value={form.origin} onChange={(e) => set("origin", e.target.value)} required className={inputClass} />
        </Field>

        <Field label="Roast level" required>
          <select value={form.roast_level} onChange={(e) => set("roast_level", e.target.value)} className={inputClass}>
            <option value="light">Light</option>
            <option value="medium">Medium</option>
            <option value="dark">Dark</option>
          </select>
        </Field>

        <Field label="Description">
          <textarea value={form.description} onChange={(e) => set("description", e.target.value)} rows={3} className={`${inputClass} resize-none`} />
        </Field>

        <div className="grid grid-cols-2 gap-4">
          <Field label="Price (USD)" required>
            <div className="relative">
              <span className="absolute left-3 top-1/2 -translate-y-1/2 text-espresso-400">$</span>
              <input type="number" step="0.01" min="0.01" value={form.price_dollars} onChange={(e) => set("price_dollars", e.target.value)} required className={`${inputClass} pl-7`} />
            </div>
          </Field>
          <Field label="Stock" required>
            <input type="number" min="0" value={form.stock_quantity} onChange={(e) => set("stock_quantity", e.target.value)} required className={inputClass} />
          </Field>
        </div>

        <label className="flex items-center gap-3 cursor-pointer">
          <input type="checkbox" checked={form.is_featured} onChange={(e) => set("is_featured", e.target.checked)} className="rounded" />
          <span className="text-sm text-espresso-700">Featured on home page</span>
        </label>

        {error && (
          <p className="text-sm text-red-600 bg-red-50 border border-red-200 rounded-lg px-4 py-2">{error}</p>
        )}
        {saved && (
          <p className="text-sm text-green-600">Changes saved.</p>
        )}

        <div className="flex gap-3 pt-2">
          <button type="submit" disabled={saving} className="bg-espresso-800 hover:bg-espresso-700 disabled:opacity-50 text-white px-6 py-2.5 rounded-lg text-sm font-medium transition-colors">
            {saving ? "Saving…" : "Save changes"}
          </button>
          <button type="button" onClick={() => router.push("/admin/products")} className="px-6 py-2.5 rounded-lg text-sm font-medium text-espresso-600 hover:bg-espresso-100 transition-colors">
            Cancel
          </button>
        </div>
      </form>
    </div>
  );
}

const inputClass = "w-full border border-espresso-200 rounded-lg px-4 py-2.5 focus:outline-none focus:ring-2 focus:ring-espresso-400";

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

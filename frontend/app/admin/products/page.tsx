"use client";

import { useEffect, useState } from "react";
import Link from "next/link";
import { listProducts, deleteProduct, Product, formatPrice } from "@/lib/api";

export default function AdminProductsPage() {
  const [products, setProducts] = useState<Product[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");

  async function loadProducts() {
    setLoading(true);
    try {
      const res = await listProducts({ limit: 100 });
      setProducts(res.data);
    } catch {
      setError("Failed to load products.");
    } finally {
      setLoading(false);
    }
  }

  useEffect(() => { loadProducts(); }, []);

  async function handleDelete(id: string, name: string) {
    if (!confirm(`Delete "${name}"? This can be undone by support.`)) return;
    try {
      await deleteProduct(id);
      setProducts((prev) => prev.filter((p) => p.id !== id));
    } catch {
      alert("Failed to delete product.");
    }
  }

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <h1 className="font-serif text-2xl font-semibold text-espresso-900">Products</h1>
        <Link
          href="/admin/products/new"
          className="bg-espresso-800 hover:bg-espresso-700 text-white px-4 py-2 rounded-lg text-sm font-medium transition-colors"
        >
          + New product
        </Link>
      </div>

      {loading ? (
        <p className="text-espresso-400">Loading…</p>
      ) : error ? (
        <p className="text-red-500">{error}</p>
      ) : (
        <div className="bg-white rounded-xl shadow-sm overflow-hidden">
          <table className="w-full text-sm">
            <thead className="bg-espresso-50 text-espresso-500 uppercase text-xs tracking-wide">
              <tr>
                <th className="px-4 py-3 text-left">Name</th>
                <th className="px-4 py-3 text-left">Origin</th>
                <th className="px-4 py-3 text-left">Roast</th>
                <th className="px-4 py-3 text-right">Price</th>
                <th className="px-4 py-3 text-right">Stock</th>
                <th className="px-4 py-3 text-right">Actions</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-espresso-100">
              {products.map((p) => (
                <tr
                  key={p.id}
                  className={`hover:bg-espresso-50 transition-colors ${p.deleted_at ? "opacity-40" : ""}`}
                >
                  <td className="px-4 py-3">
                    <span className={p.deleted_at ? "line-through" : ""}>{p.name}</span>
                    {p.is_featured && (
                      <span className="ml-2 text-xs bg-amber-100 text-amber-700 px-1.5 py-0.5 rounded">
                        featured
                      </span>
                    )}
                  </td>
                  <td className="px-4 py-3 text-espresso-500">{p.origin}</td>
                  <td className="px-4 py-3 text-espresso-500 capitalize">{p.roast_level}</td>
                  <td className="px-4 py-3 text-right font-medium">{formatPrice(p.price_cents)}</td>
                  <td className="px-4 py-3 text-right text-espresso-500">{p.stock_quantity}</td>
                  <td className="px-4 py-3 text-right">
                    <div className="flex justify-end gap-3">
                      {!p.deleted_at && (
                        <>
                          <Link
                            href={`/admin/products/${p.id}/edit`}
                            className="text-espresso-600 hover:text-espresso-900 transition-colors"
                          >
                            Edit
                          </Link>
                          <button
                            onClick={() => handleDelete(p.id, p.name)}
                            className="text-red-500 hover:text-red-700 transition-colors"
                          >
                            Delete
                          </button>
                        </>
                      )}
                    </div>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </div>
  );
}

"use client";

import { useEffect, useState, useCallback } from "react";
import { listProducts, Product, RoastLevel } from "@/lib/api";
import ProductCard from "@/components/ProductCard";

const ROAST_LEVELS: { label: string; value: RoastLevel | "" }[] = [
  { label: "All roasts", value: "" },
  { label: "Light", value: "light" },
  { label: "Medium", value: "medium" },
  { label: "Dark", value: "dark" },
];

export default function ProductsPage() {
  const [products, setProducts] = useState<Product[]>([]);
  const [roastFilter, setRoastFilter] = useState<RoastLevel | "">("");
  const [cursor, setCursor] = useState<string | undefined>();
  const [nextCursor, setNextCursor] = useState<string | undefined>();
  const [loading, setLoading] = useState(false);

  const load = useCallback(
    async (reset = false) => {
      setLoading(true);
      try {
        const res = await listProducts({
          roast_level: roastFilter || undefined,
          cursor: reset ? undefined : cursor,
          limit: 12,
        });
        setProducts((prev) => (reset ? res.data : [...prev, ...res.data]));
        setNextCursor(res.next_cursor);
      } finally {
        setLoading(false);
      }
    },
    [roastFilter, cursor],
  );

  // Reset and reload when filter changes
  useEffect(() => {
    setCursor(undefined);
    setProducts([]);
    setLoading(true);
    listProducts({ roast_level: roastFilter || undefined, limit: 12 }).then(
      (res) => {
        setProducts(res.data);
        setNextCursor(res.next_cursor);
        setLoading(false);
      },
    );
  }, [roastFilter]);

  function loadMore() {
    setCursor(nextCursor);
    load(false);
  }

  return (
    <div className="max-w-6xl mx-auto px-4 py-12">
      <div className="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4 mb-8">
        <h1 className="font-serif text-3xl font-semibold text-espresso-900">
          Our coffees
        </h1>

        {/* Client-side roast level filter — no page reload */}
        <div className="flex gap-2 flex-wrap">
          {ROAST_LEVELS.map(({ label, value }) => (
            <button
              key={value}
              onClick={() => setRoastFilter(value)}
              className={`px-4 py-2 rounded-full text-sm font-medium transition-colors ${
                roastFilter === value
                  ? "bg-espresso-800 text-white"
                  : "bg-espresso-100 text-espresso-700 hover:bg-espresso-200"
              }`}
            >
              {label}
            </button>
          ))}
        </div>
      </div>

      {loading && products.length === 0 ? (
        <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-6">
          {Array.from({ length: 6 }).map((_, i) => (
            <div key={i} className="rounded-2xl bg-espresso-100 animate-pulse aspect-[3/4]" />
          ))}
        </div>
      ) : products.length === 0 ? (
        <p className="text-center text-espresso-500 py-16">No coffees found.</p>
      ) : (
        <>
          <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-6">
            {products.map((product) => (
              <ProductCard key={product.id} product={product} />
            ))}
          </div>

          {nextCursor && (
            <div className="flex justify-center mt-12">
              <button
                onClick={loadMore}
                disabled={loading}
                className="px-8 py-3 rounded-full bg-espresso-800 text-white hover:bg-espresso-700 disabled:opacity-50 transition-colors"
              >
                {loading ? "Loading…" : "Load more"}
              </button>
            </div>
          )}
        </>
      )}
    </div>
  );
}

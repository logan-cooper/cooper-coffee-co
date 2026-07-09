import Image from "next/image";
import Link from "next/link";
import { notFound } from "next/navigation";
import { getProduct, formatPrice } from "@/lib/api";
import AddToCartButton from "@/components/AddToCartButton";

interface Props {
  params: { slug: string };
}

// Render per request: the page gates the buy button on live stock, so it
// must never be served from the build-time or on-demand static cache.
export const dynamic = "force-dynamic";

export default async function ProductPage({ params }: Props) {
  const product = await getProduct(params.slug).catch(() => null);

  if (!product) {
    notFound();
  }

  return (
    <div className="max-w-5xl mx-auto px-4 py-12">
      <Link href="/products" className="text-sm text-espresso-500 hover:text-espresso-800 mb-8 inline-block transition-colors">
        ← Back to all coffees
      </Link>

      <div className="grid grid-cols-1 md:grid-cols-2 gap-12 items-start">
        {/* Image */}
        <div className="relative aspect-square rounded-2xl overflow-hidden bg-espresso-100">
          {product.image_url ? (
            <Image
              src={product.image_url}
              alt={product.name}
              fill
              className="object-cover"
              sizes="(max-width: 768px) 100vw, 50vw"
              priority
            />
          ) : (
            <div className="absolute inset-0 flex items-center justify-center text-espresso-300">
              <svg className="w-24 h-24" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={1} d="M4 16l4.586-4.586a2 2 0 012.828 0L16 16m-2-2l1.586-1.586a2 2 0 012.828 0L20 14m-6-6h.01M6 20h12a2 2 0 002-2V6a2 2 0 00-2-2H6a2 2 0 00-2 2v12a2 2 0 002 2z" />
              </svg>
            </div>
          )}
        </div>

        {/* Details */}
        <div className="space-y-6">
          <div>
            <span className="text-xs uppercase tracking-widest text-espresso-500 font-medium">
              {product.origin}
            </span>
            <h1 className="font-serif text-4xl font-bold text-espresso-900 mt-1">
              {product.name}
            </h1>
          </div>

          <div className="flex items-center gap-3">
            <span className={`text-sm px-3 py-1 rounded-full font-medium ${
              product.roast_level === "light"  ? "bg-amber-100 text-amber-800" :
              product.roast_level === "medium" ? "bg-orange-100 text-orange-800" :
                                                 "bg-espresso-800 text-espresso-100"
            }`}>
              {product.roast_level} roast
            </span>
          </div>

          {product.description && (
            <p className="text-espresso-600 leading-relaxed">{product.description}</p>
          )}

          <div className="pt-2">
            <span className="text-3xl font-bold text-espresso-900">
              {formatPrice(product.price_cents)}
            </span>
            <span className="text-espresso-500 text-sm ml-2">/ 12oz bag</span>
          </div>

          {product.stock_quantity === 0 ? (
            <p className="text-red-500 text-sm">Out of stock</p>
          ) : (
            <AddToCartButton product={product} />
          )}

          <p className="text-xs text-espresso-400">
            Roasted to order. Ships within 2 business days.
          </p>
        </div>
      </div>
    </div>
  );
}

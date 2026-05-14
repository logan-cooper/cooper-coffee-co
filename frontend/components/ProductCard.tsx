import Image from "next/image";
import Link from "next/link";
import { Product, formatPrice } from "@/lib/api";

interface Props {
  product: Product;
}

const roastBadgeColor: Record<string, string> = {
  light:  "bg-amber-100 text-amber-800",
  medium: "bg-orange-100 text-orange-800",
  dark:   "bg-espresso-800 text-espresso-100",
};

export default function ProductCard({ product }: Props) {
  return (
    <Link
      href={`/products/${product.slug}`}
      className="group block rounded-2xl overflow-hidden bg-white shadow-sm hover:shadow-md transition-shadow"
    >
      <div className="relative aspect-square bg-espresso-100">
        {product.image_url ? (
          <Image
            src={product.image_url}
            alt={product.name}
            fill
            className="object-cover group-hover:scale-105 transition-transform duration-300"
            sizes="(max-width: 768px) 100vw, (max-width: 1200px) 50vw, 33vw"
          />
        ) : (
          <div className="absolute inset-0 flex items-center justify-center text-espresso-300">
            <svg className="w-16 h-16" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={1} d="M4 16l4.586-4.586a2 2 0 012.828 0L16 16m-2-2l1.586-1.586a2 2 0 012.828 0L20 14m-6-6h.01M6 20h12a2 2 0 002-2V6a2 2 0 00-2-2H6a2 2 0 00-2 2v12a2 2 0 002 2z" />
            </svg>
          </div>
        )}
      </div>

      <div className="p-4 space-y-2">
        <div className="flex items-start justify-between gap-2">
          <h3 className="font-serif font-semibold text-espresso-900 leading-tight">
            {product.name}
          </h3>
          <span className={`shrink-0 text-xs px-2 py-0.5 rounded-full font-medium ${roastBadgeColor[product.roast_level]}`}>
            {product.roast_level}
          </span>
        </div>
        <p className="text-sm text-espresso-500">{product.origin}</p>
        <p className="font-semibold text-espresso-700">{formatPrice(product.price_cents)}</p>
      </div>
    </Link>
  );
}

import Link from "next/link";
import Image from "next/image";
import { listProducts } from "@/lib/api";
import ProductCard from "@/components/ProductCard";

// This is a server component — runs at request time, crawlable by search engines.
// force-dynamic keeps it out of the build-time static cache, where the API is
// unreachable and an empty featured list would be baked in.
export const dynamic = "force-dynamic";

export default async function HomePage() {
  const { data: featured } = await listProducts({ roast_level: undefined, limit: 6 })
    .then((res) => ({ data: res.data.filter((p) => p.is_featured) }))
    .catch(() => ({ data: [] }));

  return (
    <>
      {/* Hero */}
      <section className="bg-espresso-900 text-white py-24 px-4">
        <div className="max-w-3xl mx-auto text-center space-y-6">
          <p className="text-espresso-400 uppercase tracking-widest text-sm font-medium">
            Small-batch roasted
          </p>
          <h1 className="font-serif text-5xl md:text-6xl font-bold leading-tight">
            Coffee worth slowing down for
          </h1>
          <p className="text-espresso-300 text-lg max-w-xl mx-auto">
            Direct-trade beans roasted to order in small batches. From bright Ethiopians to
            earthy Sumatrans — every bag tells the story of its origin.
          </p>
          <div className="flex flex-col sm:flex-row gap-4 justify-center pt-2">
            <Link
              href="/products"
              className="bg-espresso-600 hover:bg-espresso-500 text-white px-8 py-3 rounded-full font-medium transition-colors border border-espresso-500"
            >
              Shop the catalog
            </Link>
          </div>
        </div>
      </section>

      {/* Featured products */}
      {featured.length > 0 && (
        <section className="max-w-6xl mx-auto px-4 py-16">
          <div className="flex items-center justify-between mb-8">
            <h2 className="font-serif text-2xl font-semibold text-espresso-900">
              Featured coffees
            </h2>
            <Link href="/products" className="text-sm text-espresso-500 hover:text-espresso-800 transition-colors">
              View all →
            </Link>
          </div>
          <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-6">
            {featured.map((product) => (
              <ProductCard key={product.id} product={product} />
            ))}
          </div>
        </section>
      )}

      {/* Tampa origin */}
      <section className="bg-white py-20 px-4">
        <div className="max-w-6xl mx-auto grid grid-cols-1 md:grid-cols-2 gap-12 items-center">
          {/* Story + big logo */}
          <div className="space-y-5 text-center md:text-left">
            <p className="uppercase tracking-widest text-sm font-medium text-espresso-600">
              Where it&apos;s roasted
            </p>
            <h2 className="font-serif text-4xl md:text-5xl font-bold text-espresso-900 leading-tight">
              From Tampa, with love
            </h2>
            <p className="text-espresso-700 leading-relaxed text-lg">
              Cooper Coffee Co. is roasted by hand in Tampa, Florida — on the sunny Gulf Coast.
              Every bag is roasted to order in small batches, then shipped fresh to your door.
            </p>
            <div className="flex justify-center md:justify-start pt-4">
              <Image
                src="/logo.png"
                alt="Cooper Coffee Co."
                width={200}
                height={200}
                className="object-contain"
              />
            </div>
          </div>

          {/* Florida map */}
          <div className="bg-espresso-50 rounded-2xl p-8 border border-espresso-200 shadow-sm">
            <Image
              src="/florida.png"
              alt="Florida — Cooper Coffee Co. is roasted in Tampa"
              width={600}
              height={600}
              className="w-full h-auto object-contain"
              priority
            />
          </div>
        </div>
      </section>

      {/* Value props */}
      <section className="bg-espresso-100 py-16 px-4">
        <div className="max-w-4xl mx-auto grid grid-cols-1 md:grid-cols-3 gap-8 text-center">
          {[
            { title: "Roasted fresh", body: "Every order roasted within 48 hours of shipping." },
            { title: "Direct trade", body: "We source from farms we trust, paying fair prices." },
            { title: "Free shipping", body: "On orders over $40. No subscriptions required." },
          ].map((item) => (
            <div key={item.title} className="space-y-2">
              <h3 className="font-serif font-semibold text-espresso-900">{item.title}</h3>
              <p className="text-espresso-600 text-sm">{item.body}</p>
            </div>
          ))}
        </div>
      </section>
    </>
  );
}

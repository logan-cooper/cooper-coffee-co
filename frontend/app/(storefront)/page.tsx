import Link from "next/link";
import Image from "next/image";
import { listProducts } from "@/lib/api";
import ProductCard from "@/components/ProductCard";

// This is a server component — runs at request time, crawlable by search engines.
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
            <svg viewBox="0 0 420 520" className="w-full h-auto" xmlns="http://www.w3.org/2000/svg">
              {/* Accurate Florida outline — panhandle, Big Bend, peninsula, Keys */}
              <path
                d="M 28,88 L 72,73 L 110,70 L 150,60 L 188,54 L 225,53 L 268,61 L 290,70
                   L 298,98 L 310,138 L 326,178 L 320,220
                   C 312,260 300,300 290,338
                   L 280,375 L 268,408 L 252,428
                   L 232,442 L 205,450 L 178,448 L 155,438 L 138,425
                   C 126,410 122,390 125,368
                   L 130,345 L 136,322 L 142,300 L 148,280
                   C 152,270 162,260 175,254 L 192,252
                   C 194,262 185,275 168,282 L 152,288
                   L 145,272 L 138,252 L 130,228
                   C 118,200 105,170 94,144
                   L 78,118 L 55,95 L 28,88 Z"
                fill="#fdf0f0"
                stroke="#8c1c1c"
                strokeWidth="2.5"
                strokeLinejoin="round"
                strokeLinecap="round"
              />

              {/* Tampa star — west coast, Tampa Bay head */}
              <g transform="translate(192, 252)">
                <circle r="18" fill="#8c1c1c" opacity="0.15" />
                <polygon
                  points="0,-12 3.5,-4 12,-4 5.5,2 7.8,10 0,5.5 -7.8,10 -5.5,2 -12,-4 -3.5,-4"
                  fill="#8c1c1c"
                  stroke="#3d0a0a"
                  strokeWidth="1"
                  strokeLinejoin="round"
                />
              </g>

              {/* Coffee cup — inland from Tampa */}
              <g transform="translate(238, 242)">
                <path d="M -5 -12 Q -3 -16 -5 -19" fill="none" stroke="#8c1c1c" strokeWidth="1.6" strokeLinecap="round" />
                <path d="M 0 -12 Q 2 -16 0 -19" fill="none" stroke="#8c1c1c" strokeWidth="1.6" strokeLinecap="round" />
                <path d="M 5 -12 Q 7 -16 5 -19" fill="none" stroke="#8c1c1c" strokeWidth="1.6" strokeLinecap="round" />
                <path d="M -10 -10 L -10 4 Q -10 9 -5 9 L 5 9 Q 10 9 10 4 L 10 -10 Z" fill="#8c1c1c" />
                <path d="M 10 -5 Q 17 -5 17 0 Q 17 5 10 5" fill="none" stroke="#8c1c1c" strokeWidth="2.2" />
                <ellipse cx="0" cy="11" rx="14" ry="2.2" fill="#3d0a0a" />
              </g>

              {/* Tampa label */}
              <text x="192" y="292" textAnchor="middle" fontFamily="Georgia, serif" fontSize="16" fill="#3d0a0a" fontWeight="700">Tampa</text>
              <text x="192" y="308" textAnchor="middle" fontFamily="sans-serif" fontSize="9" fill="#8c1c1c" letterSpacing="2">OUR ROASTERY</text>
            </svg>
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

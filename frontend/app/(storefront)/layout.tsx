import Navbar from "@/components/Navbar";

export default function StorefrontLayout({ children }: { children: React.ReactNode }) {
  return (
    <div className="min-h-screen">
      <Navbar />
      <main>{children}</main>
      <footer className="border-t border-espresso-200 mt-16 py-10 bg-espresso-900 text-center text-sm text-espresso-400">
        © {new Date().getFullYear()} Cooper Coffee Co. — Small-batch roasted with care.
      </footer>
    </div>
  );
}

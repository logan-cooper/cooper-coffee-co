"use client";

import "./globals.css";
import { useEffect } from "react";
import { configureAmplify } from "@/lib/auth";

export default function RootLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  useEffect(() => {
    configureAmplify();
  }, []);

  return (
    <html lang="en">
      <body className="bg-espresso-50 text-espresso-900 antialiased">
        {children}
      </body>
    </html>
  );
}

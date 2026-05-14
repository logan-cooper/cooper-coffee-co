import type { Config } from "tailwindcss";

const config: Config = {
  content: [
    "./pages/**/*.{js,ts,jsx,tsx,mdx}",
    "./components/**/*.{js,ts,jsx,tsx,mdx}",
    "./app/**/*.{js,ts,jsx,tsx,mdx}",
  ],
  theme: {
    extend: {
      colors: {
        espresso: {
          50:  "#faf7f5",
          100: "#f2ece6",
          200: "#e2d4c8",
          300: "#c9b09a",
          400: "#b08868",
          500: "#9a6e4e",
          600: "#845a3e",
          700: "#6c4734",
          800: "#5a3c2e",
          900: "#4d3329",
          950: "#291915",
        },
      },
      fontFamily: {
        serif: ["Georgia", "serif"],
      },
    },
  },
  plugins: [],
};

export default config;

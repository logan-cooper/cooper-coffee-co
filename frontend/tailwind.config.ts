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
          50:  "#fefafa",
          100: "#fdf0f0",
          200: "#f5d0d0",
          300: "#eca8a8",
          400: "#da6868",
          500: "#c03535",
          600: "#8c1c1c",
          700: "#731616",
          800: "#5c1111",
          900: "#3d0a0a",
          950: "#220606",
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

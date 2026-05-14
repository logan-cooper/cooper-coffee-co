/** @type {import('next').NextConfig} */
const nextConfig = {
  output: "standalone",
  images: {
    remotePatterns: [
      {
        protocol: "https",
        hostname: "*.cloudfront.net",
      },
      {
        // LocalStack in dev
        protocol: "http",
        hostname: "localhost",
        port: "4566",
      },
    ],
  },
};

export default nextConfig;

import type { NextConfig } from "next";

const internalApiUrl = process.env.INTERNAL_API_URL || "http://localhost:8080";

const nextConfig: NextConfig = {
  skipTrailingSlashRedirect: true,
  async redirects() {
    return [
      {
        source: "/test_websocket_client.html",
        destination: "/auth/login",
        permanent: false,
      },
    ];
  },
  async rewrites() {
    return [
      {
        source: "/api/v1",
        destination: `${internalApiUrl}/api/v1/`,
      },
      {
        source: "/api/v1/",
        destination: `${internalApiUrl}/api/v1/`,
      },
      {
        source: "/api/v1/:path*",
        destination: `${internalApiUrl}/api/v1/:path*`,
      },
    ];
  },
};

export default nextConfig;

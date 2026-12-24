import type { NextConfig } from "next";

const nextConfig: NextConfig = {
  async rewrites() {
    return [
      {
        source: "/api/articles",
        destination: `${process.env.API_URL || "http://127.0.0.1:8080"}/articles`,
      },
      {
        source: "/api/articles/:id",
        destination: `${process.env.API_URL || "http://127.0.0.1:8080"}/articles/:id`,
      },
      {
        source: "/api/users",
        destination: `${process.env.API_URL || "http://127.0.0.1:8080"}/users`,
      },
      {
        source: "/api/sessions/:path*",
        destination: `${process.env.API_URL || "http://127.0.0.1:8080"}/sessions/:path*`,
      },
    ];
  },
};
export default nextConfig;

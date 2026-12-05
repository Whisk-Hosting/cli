import type { NextConfig } from "next";

const config: NextConfig = {
  output: "standalone",
  serverExternalPackages: ["pino", "@sentry/node", "@opentelemetry/sdk-trace-node", "@opentelemetry/instrumentation-undici"],
  poweredByHeader: false,
};

export default config;

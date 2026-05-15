# syntax=docker/dockerfile:1

# 1. Base stage: Set up Node and Corepack
FROM node:25.9.0-trixie-slim AS base

# Enable Corepack 
RUN npm install -g corepack@latest --force && corepack enable
WORKDIR /app

# 2. Dependencies stage: Install app dependencies
FROM base AS deps
# Copy configuration and lockfiles
COPY .yarn ./.yarn
COPY .yarnrc.yml package.json yarn.lock ./
COPY apps/about/package.json ./apps/about/package.json
COPY apps/web/package.json ./apps/web/package.json
# Use --immutable for strict, reproducible builds
RUN yarn install --immutable

# 3. Build stage: Copy source and compile
FROM base AS builder
COPY --from=deps /app /app
COPY apps/web ./apps/web

# Build using the workspace name "web"
ENV NEXT_TELEMETRY_DISABLED=1
RUN yarn workspace web build

# 4. Runner stage
FROM base AS runner
ENV NODE_ENV=production
ENV NEXT_TELEMETRY_DISABLED=1

RUN addgroup --system --gid 1001 nodejs
RUN adduser --system --uid 1001 nextjs

COPY --from=builder /app/apps/web/public ./apps/web/public
COPY --from=builder --chown=nextjs:nodejs /app/apps/web/.next/standalone ./
COPY --from=builder --chown=nextjs:nodejs /app/apps/web/.next/static ./apps/web/.next/static
COPY --from=builder --chown=nextjs:nodejs /app/apps/web/.next/cache ./apps/web/.next/cache

USER nextjs
EXPOSE 3000
ENV PORT=3000

CMD ["node", "apps/web/server.js"]

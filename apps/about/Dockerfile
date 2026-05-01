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

ARG NEXT_PUBLIC_APP_URL
ENV NEXT_PUBLIC_APP_URL=$NEXT_PUBLIC_APP_URL
ENV NEXT_TELEMETRY_DISABLED=1

COPY --from=deps /app /app
COPY apps/about ./apps/about

# Build using the workspace name "web"
ENV NEXT_TELEMETRY_DISABLED=1
RUN yarn workspace about build

# 4. Runner stage
FROM nginx:1.29.8-trixie AS runner

# Explicitly choosing to run nginx as root 
COPY apps/about/nginx.conf /etc/nginx/conf.d/default.conf
COPY --from=builder /app/apps/about/out /usr/share/nginx/html

EXPOSE 80

# syntax=docker/dockerfile:1.7

# -----------------------------------------------------------------------------
# deps: install node_modules using the npm that ships with node:20-alpine.
# We intentionally avoid corepack/pnpm inside the container: corepack reaches
# out to registry.npmjs.org on first use and is brittle on hosts with flaky
# BuildKit DNS. npm is already present, supports fetch retries, and works from
# package.json alone (no lockfile required for a PoC).
# -----------------------------------------------------------------------------
FROM node:20-alpine AS deps
WORKDIR /app
RUN npm config set fetch-retries 5 \
 && npm config set fetch-retry-mintimeout 20000 \
 && npm config set fetch-retry-maxtimeout 180000
COPY package.json package-lock.json* ./
RUN if [ -f package-lock.json ]; then \
      npm ci --no-audit --no-fund; \
    else \
      npm install --no-audit --no-fund; \
    fi

# -----------------------------------------------------------------------------
# dev: used by docker-compose.override.yml for hot reload.
# Vite is invoked via the locally installed binary so we don't need pnpm here.
# -----------------------------------------------------------------------------
FROM deps AS dev
WORKDIR /app
COPY . .
EXPOSE 5173
CMD ["npx", "--no-install", "vite", "--host", "0.0.0.0", "--port", "5173"]

# -----------------------------------------------------------------------------
# build: produce static dist assets
# -----------------------------------------------------------------------------
FROM deps AS build
WORKDIR /app
ARG VITE_API_URL=http://localhost:8080/api/v1
ENV VITE_API_URL=$VITE_API_URL
COPY . .
RUN npm run build

# -----------------------------------------------------------------------------
# runtime: nginx serving built assets
# -----------------------------------------------------------------------------
FROM nginx:1.27-alpine AS runtime
COPY --from=build /app/dist /usr/share/nginx/html
COPY nginx.conf /etc/nginx/conf.d/default.conf
EXPOSE 80
CMD ["nginx", "-g", "daemon off;"]

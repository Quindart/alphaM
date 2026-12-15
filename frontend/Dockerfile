FROM node:24-alpine AS build
RUN corepack enable && corepack prepare pnpm@11.21.0 --activate
WORKDIR /src
COPY frontend/app/package.json frontend/app/pnpm-lock.yaml frontend/app/pnpm-workspace.yaml frontend/app/
COPY frontend/landing/package.json frontend/landing/pnpm-lock.yaml frontend/landing/
RUN cd frontend/app && pnpm install --frozen-lockfile && cd ../landing && pnpm install --frozen-lockfile
COPY frontend frontend
RUN cd frontend/app && pnpm build && cd ../landing && pnpm build

FROM nginx:1.27-alpine
COPY deploy/nginx/web.conf /etc/nginx/conf.d/default.conf
COPY deploy/nginx/cloudflare-ips.conf /etc/nginx/snippets/cloudflare-ips.conf
COPY deploy/nginx/api-proxy.conf /etc/nginx/snippets/api-proxy.conf
COPY deploy/nginx/security-headers.conf /etc/nginx/snippets/security-headers.conf
COPY --from=build /src/frontend/landing/dist /usr/share/nginx/html
COPY --from=build /src/frontend/app/dist /usr/share/nginx/html/app

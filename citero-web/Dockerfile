FROM oven/bun:1-alpine AS builder

WORKDIR /app

COPY package.json bun.lock ./
RUN bun install --frozen-lockfile

COPY . .

ARG PUBLIC_API_BASE_URL=http://localhost:8080
ENV PUBLIC_API_BASE_URL=${PUBLIC_API_BASE_URL}

RUN bun run build

FROM oven/bun:1-alpine

WORKDIR /app

RUN apk add --no-cache wget

COPY --from=builder /app/build ./build
COPY --from=builder /app/package.json ./package.json

RUN chown -R bun:bun /app

USER bun

ENV NODE_ENV=production
ENV PORT=5173
ENV HOST=0.0.0.0

EXPOSE 5173

CMD ["bun", "./build/index.js"]

FROM node:22-slim

WORKDIR /app

RUN apt-get update \
    && apt-get install -y --no-install-recommends ca-certificates curl \
    && rm -rf /var/lib/apt/lists/*

COPY package.json package-lock.json ./
RUN npm ci

COPY . .
RUN npm run build \
    && mkdir -p /app/.mastra/data \
    && chown -R node:node /app

USER node

EXPOSE 4111

CMD ["node", ".mastra/output/index.mjs"]

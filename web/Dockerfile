FROM node:20 AS builder

WORKDIR /app

# Install dependencies
COPY package.json pnpm-lock.yaml ./
RUN npm install -g pnpm

# Copy source
COPY . .

# Install dependencies without shamefully-hoist
RUN pnpm install --ignore-scripts

# Build - force reinstall vite to ensure bin is linked
RUN pnpm rebuild vite && pnpm run build

# Final stage
FROM nginx:alpine

# Copy build artifacts
COPY --from=builder /app/dist /usr/share/nginx/html

# Copy nginx config
COPY docker-nginx.conf /etc/nginx/conf.d/default.conf

EXPOSE 80

CMD ["nginx", "-g", "daemon off;"]

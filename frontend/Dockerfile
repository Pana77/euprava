FROM node:24 AS development
WORKDIR /app
COPY package*.json ./
RUN npm ci
COPY . .
ENV API_PROXY_TARGET=http://host.docker.internal:8080
EXPOSE 5173
CMD ["npm", "run", "dev"]

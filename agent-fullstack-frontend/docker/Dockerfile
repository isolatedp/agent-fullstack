# Stage 1: build
FROM node:20-alpine AS build
WORKDIR /app
COPY agent-fullstack-frontend/code/ .
RUN npm install
RUN npm run build

# Stage 2: serve
FROM node:20-alpine
WORKDIR /app
COPY --from=build /app/dist /app/dist
RUN npm install -g serve
EXPOSE 3000
CMD ["serve", "dist", "-l", "3000"]

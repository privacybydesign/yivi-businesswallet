# syntax=docker/dockerfile:1
FROM --platform=$BUILDPLATFORM node:26-alpine

ENV NODE_ENV=development

WORKDIR /app

COPY package.json package-lock.json ./

RUN npm ci --ignore-scripts

# The source, entrypoint included, comes from the bind mount in compose.override.yaml.

EXPOSE 5173

ENTRYPOINT ["sh", "/app/src/docker/development/entrypoint.sh"]

CMD ["npm", "run", "dev"]
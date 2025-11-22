# Reverse Proxy Stack

This repository provides an nginx-based reverse proxy that terminates TLS and bridges traffic between external clients and internal backend containers.

## Layout

- `docker-compose.yml` &mdash; defines the `reverse-proxy` service plus the `primetop-external` (public) and `primetop-internal` (service-to-service) networks.
- `reverse-proxy/nginx.conf` &mdash; nginx configuration with HTTPS, HTTP/2, and permissive CORS for the upcoming Vue client.
- `reverse-proxy/certs/` &mdash; mount point for `fullchain.pem` and `privkey.pem`.
- `reverse-proxy/conf.d/` &mdash; drop in additional nginx snippets if needed.

## Usage

1. Place your TLS certificate and key inside `reverse-proxy/certs/` (see the README in that folder for a self-signed example).
2. Adjust the target backend host/port through the `BACKEND_HOST` and `BACKEND_PORT` variables in `docker-compose.yml`. By default nginx forwards to a container named `backend` listening on port `8080` on the `primetop-internal` network.
3. Add your Go backend container to the `primetop-internal` network so only internal services can reach it:

   ```yaml
   backend:
     image: primetop/backend:latest
     networks:
       primetop-internal:
         aliases:
           - backend
   ```

4. If you host the Vue client inside Docker on the same machine, join it to `primetop-external` so it can issue HTTPS calls to `reverse-proxy` without exposing its container port:

   ```yaml
   vue-client:
     build: ./client
     networks:
       primetop-external:
   ```

5. Start the stack:

   ```powershell
   docker compose up -d reverse-proxy
   ```

The proxy exposes `80` and `443` on the host. Port `80` simply upgrades requests to HTTPS. Port `443` terminates TLS, enforces HTTP/2, injects HSTS headers, and proxies traffic to the configured backend. CORS headers are returned for every response so the Vue SPA can interact with the Go API even when the SPA is served from a different origin.

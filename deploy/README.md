VPS deployment using Docker Compose

Quick steps to get EEP running on a fresh Ubuntu/Debian VPS:

1. Install Docker and Docker Compose plugin:

```bash
sudo apt update
sudo apt install -y docker.io docker-compose-plugin
sudo usermod -aG docker $USER
newgrp docker
```

2. Clone the repo and create `.env` from `.env.example`:

```bash
git clone <your-repo> eep
cd eep
cp .env.example .env
# Edit .env and set DB password, JWT_SECRET, APP_HOST, etc.
```

3. Start the stack:

```bash
docker compose -f docker-compose.prod.yml up -d --build
```

4. Verify:

```bash
docker compose -f docker-compose.prod.yml ps
curl -f http://localhost:8080/healthz
```

5. Optional: install Nginx on the VPS and use the provided `nginx.conf` as a reverse proxy (see `nginx.conf`)

Notes:
- For production TLS, obtain certificates with Certbot or use a hosted load balancer.
- Consider using a managed Postgres for backups and durability; update `DATABASE_URL` accordingly.

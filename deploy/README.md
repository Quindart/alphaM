# Deploying AlphaM to the VPS

## One-time bootstrap
1. Ubuntu 24.04, >=16GB RAM, >=4 vCPU. Install Docker Engine + compose plugin, `shellcheck`.
2. `adduser deploy && usermod -aG docker deploy`; add the Jenkins public key (credential `vps-ssh`) to `~deploy/.ssh/authorized_keys`.
3. ufw: open only 22 (Jenkins IP) and 80/443 for Cloudflare ranges:
   ```bash
   for ip in $(curl -s https://www.cloudflare.com/ips-v4) $(curl -s https://www.cloudflare.com/ips-v6); do ufw allow proto tcp from $ip to any port 80,443; done
   ufw allow from <JENKINS_IP> to any port 22 && ufw enable
   ```
4. `mkdir -p /srv/alpham/{staging,prod,certs} && git clone <repo> /srv/alpham/repo && chown -R deploy /srv/alpham`
5. Cloudflare: SSL mode **Full (strict)**; create an Origin Certificate and store it as `/srv/alpham/certs/origin.pem`, `origin.key` (chmod 600).
6. Per environment create `/srv/alpham/<env>/.env` by hand as user `deploy`: `umask 077; mkdir -p /srv/alpham/<env>; $EDITOR /srv/alpham/<env>/.env`, then confirm `chmod 600`. Required variable names (compose and the API refuse to start if `APP_ENV`, `ALLOWED_ORIGINS` or `GOOGLE_REDIRECT_URL` are missing): `APP_ENV, PUBLIC_HOST, PUBLIC_BASE_URL, ALLOWED_ORIGINS, GOOGLE_CLIENT_ID, GOOGLE_CLIENT_SECRET, GOOGLE_REDIRECT_URL, ADMIN_EMAILS, INTEGRATIONS_MASTER_KEY, POSTGRES_PASSWORD, ALPHAM_API_DB_PASSWORD, ALPHAM_ANALYSIS_DB_PASSWORD, GHCR_ORG, GHCR_USER, GHCR_TOKEN` (prod also `R2_REMOTE`). Set `APP_ENV=staging` or `APP_ENV=prod` (the API rejects anything but dev|test|staging|prod, and in staging/prod requires https origins and the Google settings), `ALLOWED_ORIGINS=https://<PUBLIC_HOST>`, `GOOGLE_REDIRECT_URL=https://<PUBLIC_HOST>/api/v1/auth/google/callback`. `INTEGRATIONS_MASTER_KEY`: `openssl rand -base64 32`. The file is sourced by bash, so values must be shell-safe (single-quote any value with spaces or special characters). Never commit it; Jenkins does not hold it.
6b. Seed host keys so `StrictHostKeyChecking=yes` works: as the Jenkins user on the agent, `ssh-keyscan -H <VPS_HOST> >> ~/.ssh/known_hosts` and verify the fingerprint against the VPS (`ssh-keygen -lf /etc/ssh/ssh_host_ed25519_key.pub`).
7. `docker network create edge`, then `PROD_HOST=... STAGING_HOST=... docker compose -f deploy/compose/docker-compose.edge.yml up -d`.
8. Backups: install `rclone`, configure remote `r2` (Cloudflare R2, a dedicated access key scoped to the `alpham-backups` bucket), add `R2_REMOTE=r2:alpham-backups/prod` to `/srv/alpham/prod/.env`, and add to the `deploy` crontab: `15 2 * * * /srv/alpham/repo/deploy/scripts/backup.sh prod >> /srv/alpham/prod/backup.log 2>&1`. `deploy.sh prod` also runs `backup.sh` before pulling and aborts if it fails. 14 local copies are kept (R2 copies older than 15 days are deleted). Restore: `docker exec -i alpham-prod-postgres-1 pg_restore -U postgres -d alpham --clean < file.dump`.
9. Cloudflare Cache Rules: cache `/app/assets/*` (Edge TTL 1 year); bypass cache for `/api/*`.
10. Google Cloud Console -> OAuth client: add redirect URI `https://<host>/api/v1/auth/google/callback` for each environment.

11. Staging is public to anyone with the URL: put it behind Cloudflare Access (recommended; nginx basic auth is intentionally not used).
12. Rate limiting and real IP (`deploy/nginx/web.conf`): `/api/v1/auth/` 10 req/min per IP (burst 5), `/api/v1/chat/` 30 req/min (burst 10), excess gets 429. The client IP is taken from `CF-Connecting-IP` only when the peer is a Cloudflare range or a private/docker range (`deploy/nginx/cloudflare-ips.conf`). Refresh the Cloudflare ranges occasionally: regenerate the `set_real_ip_from` lines from `https://www.cloudflare.com/ips-v4` and `/ips-v6`, keep the private-range block at the bottom, commit, redeploy web. nginx error_log is `crit` so query strings (prompts, OAuth codes) never reach logs.
13. Containers have `mem_limit` (postgres 1g, redis 600m, analysis 1g, api 256m, web 64m, migrate 128m/256m) and healthchecks; the api probe is `/server healthcheck` (distroless has no curl).

## Jenkins
- Multibranch Pipeline, Script Path `deploy/jenkins/Jenkinsfile`. Agent needs docker (+buildx), go >= 1.26, buf, node/pnpm, uv, trivy, shellcheck.
- Credential IDs: `ghcr-token`, `vps-ssh`. Global env vars: `VPS_HOST`, `STAGING_HOST`, `PROD_HOST`.

## Day to day
- Push to `main`: builds, pushes `<sha>` and `staging` images, deploys staging, runs smoke.
- Tag `vX.Y.Z`: retags the `<sha>` image (no rebuild), waits for approval, deploys prod.
- A failed health check (`/api/v1/me` must return 401 within 120s) triggers an automatic rollback (also on pull/up failure): `rollback.sh` redeploys only `api analysis web` at `current_tag` with `--no-deps`, so no migrate-* service runs, no backup is taken, and tags are left untouched. It uses the compose file of the currently checked-out commit. A failed rollback prints `ROLLBACK FAILED` and exits non-zero.
- Manual rollback: `deploy/scripts/deploy.sh prod $(cat /srv/alpham/prod/previous_tag)`.
- Migrations must be backward compatible (expand, deploy, contract in a later release): rollback skips migrations entirely and never runs down-migrations, so old images must work against the newer schema.

## Chat / Claude keys

- `INTEGRATIONS_MASTER_KEY`: `openssl rand -base64 32`. It encrypts the stored Anthropic keys; keep a separate backup — losing it makes every stored key unreadable (re-enter them).
- `INTERNAL_GRPC_TOKEN`: `openssl rand -hex 32`. Shared by `api` and `analysis`; analysis uses it to fetch decrypted keys over the internal gRPC.
- Claude keys are entered by an admin (`/app/admin/integrations/anthropic` in chat-2, or `POST /api/v1/admin/llm-keys`). The API only ever returns the last 4 characters.
- The `uploads` volume holds chat attachments; include it in backups.
- After a staging deploy: `ANTHROPIC_TEST_KEY=... BASE_URL=https://<host> ./scripts/chat-smoke.sh` (set the key in your shell, never commit or paste it).

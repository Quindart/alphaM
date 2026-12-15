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
6. Per environment create `/srv/alpham/<env>/.env` (chmod 600, owner `deploy`) with: `APP_ENV, PUBLIC_HOST, PUBLIC_BASE_URL, ALLOWED_ORIGINS, GOOGLE_CLIENT_ID, GOOGLE_CLIENT_SECRET, GOOGLE_REDIRECT_URL, ADMIN_EMAILS, INTEGRATIONS_MASTER_KEY, POSTGRES_PASSWORD, ALPHAM_API_DB_PASSWORD, ALPHAM_ANALYSIS_DB_PASSWORD, GHCR_ORG, GHCR_USER, GHCR_TOKEN`. `INTEGRATIONS_MASTER_KEY`: `openssl rand -base64 32`. Contents come from the Jenkins secret-file credential `alpham-<env>-env`. **Never commit this file.**
7. `docker network create edge`, then `PROD_HOST=... STAGING_HOST=... docker compose -f deploy/compose/docker-compose.edge.yml up -d`.
8. Backups: install `rclone`, configure remote `r2` (Cloudflare R2, a dedicated access key scoped to the `alpham-backups` bucket), add `R2_REMOTE=r2:alpham-backups/prod` to `/srv/alpham/prod/.env`, and add to the `deploy` crontab: `15 2 * * * /srv/alpham/repo/deploy/scripts/backup.sh prod >> /srv/alpham/prod/backup.log 2>&1`. `deploy.sh prod` also runs `backup.sh` before pulling and aborts if it fails. 14 local copies are kept (R2 copies older than 15 days are deleted). Restore: `docker exec -i alpham-prod-postgres-1 pg_restore -U postgres -d alpham --clean < file.dump`.
9. Cloudflare Cache Rules: cache `/app/assets/*` (Edge TTL 1 year); bypass cache for `/api/*`.
10. Google Cloud Console -> OAuth client: add redirect URI `https://<host>/api/v1/auth/google/callback` for each environment.

## Jenkins
- Multibranch Pipeline, Script Path `deploy/jenkins/Jenkinsfile`. Agent needs docker (+buildx), go >= 1.26, buf, node/pnpm, uv, trivy, shellcheck.
- Credential IDs: `ghcr-token`, `vps-ssh`, `alpham-staging-env`, `alpham-prod-env`. Global env vars: `VPS_HOST`, `STAGING_HOST`, `PROD_HOST`.

## Day to day
- Push to `main`: builds, pushes `<sha>` and `staging` images, deploys staging, runs smoke.
- Tag `vX.Y.Z`: retags the `<sha>` image (no rebuild), waits for approval, deploys prod.
- A failed health check (`/api/v1/me` must return 401 within 120s) triggers an automatic redeploy of `current_tag`.
- Manual rollback: `deploy/scripts/deploy.sh prod $(cat /srv/alpham/prod/previous_tag)`.
- Migrations must be backward compatible (expand, deploy, contract in a later release): rollback never runs down-migrations.

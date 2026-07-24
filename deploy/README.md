# Deployment templates for `/opt/backups`

If your Git repository root is **`/opt/backups`** (source + production compose), copy these files once:

```bash
cp pgvault-src/deploy/gitignore /opt/backups/.gitignore
cp pgvault-src/deploy/docker-compose.example.yml /opt/backups/docker-compose.example.yml
cp pgvault-src/deploy/env.example /opt/backups/.env.example
```

Your live `docker-compose.yml` and `.env` stay **gitignored** and are never pushed.

If your Git repository root is **`pgvault-src/`** only, the root `.gitignore` inside `pgvault-src/` is enough — you do not need this folder at the parent level.

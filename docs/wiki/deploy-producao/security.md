# Security and Hardening

Security practices for Evolution GO production environments.

## Contents

- [Security Principles](#security-principles)
- [Authentication and API Keys](#authentication-and-api-keys)
- [Secret Management](#secret-management)
- [Network Security](#network-security)
- [Container Hardening](#container-hardening)
- [SSL/TLS](#ssltls)
- [Database Security](#database-security)
- [Secure Backups](#secure-backups)
- [Attack Protection](#attack-protection)
- [Auditing and Compliance](#auditing-and-compliance)
- [Incident Response](#incident-response)
- [Security Checklist](#security-checklist)
- [Additional Resources](#additional-resources)

---

## Security Principles

### Defense in Depth

Implement multiple layers of protection:
- Strong authentication
- Firewall and network isolation
- Encryption in transit and at rest
- Monitoring and auditing
- Backup and disaster recovery

### Least Privilege

Grant only the minimum permissions required:
- Do not run containers as root
- Use credentials with limited scope
- Restrict network access
- Separate environments

### Secure by Default

- Use secure settings from installation onward
- Require HTTPS in production
- Enable audit logs
- Require strong credentials

### Requirements by Environment

| Environment | Minimum Security |
|-------------|------------------|
| **Development** | Strong API key, non-default passwords |
| **Staging** | + Firewall, backups, logs |
| **Production** | + HTTPS, monitoring, auditing, secret management |

---

## Authentication and API Keys

### Generate API Keys

Use cryptographically secure keys:

```bash
# UUID v4 (recommended)
uuidgen

# 64 hexadecimal characters
openssl rand -hex 32

# URL-safe base64
python3 -c "import secrets; print(secrets.token_urlsafe(32))"
```

**Example of a strong key:**
```
df16caad-d0d2-41b2-bec5-75b90048a0db
```

**Avoid:**
- Default or predictable values
- Common passwords or sequences
- Reusing keys across environments

### Key Rotation

**Recommended policy:**
- Rotate periodically (every 90 days)
- Rotate immediately if a key is compromised
- Allow a transition period for clients to update

**Rotation process:**

1. Generate a new key
2. Update the server configuration
3. Notify integrating clients
4. Set a migration deadline
5. Disable the old key

### Rate Limiting

Limit requests per API key through NGINX:

```nginx
http {
    map $http_apikey $limit_key {
        default $http_apikey;
        "" $binary_remote_addr;
    }

    limit_req_zone $limit_key zone=api_limit:10m rate=100r/s;

    server {
        location / {
            limit_req zone=api_limit burst=200 nodelay;
            limit_req_status 429;
            proxy_pass http://evolution-go:4000;
        }
    }
}
```

---

## Secret Management

### Docker Secrets (Swarm)

```bash
# Create secrets
echo "postgres_password" | docker secret create postgres_password -
echo "$(uuidgen)" | docker secret create evolution_api_key -

# docker-compose.swarm.yml
services:
  evolution-go:
    secrets:
      - evolution_api_key
      - postgres_password
    environment:
      GLOBAL_API_KEY_FILE: /run/secrets/evolution_api_key
      POSTGRES_PASSWORD_FILE: /run/secrets/postgres_password

secrets:
  evolution_api_key:
    external: true
  postgres_password:
    external: true
```

### Kubernetes Secrets

```bash
# Create secrets
kubectl create secret generic evolution-secrets \
  --from-literal=GLOBAL_API_KEY=$(uuidgen) \
  --from-literal=POSTGRES_PASSWORD=$(openssl rand -base64 32) \
  --namespace=evolution-go

# Enable encryption at rest
# https://kubernetes.io/docs/tasks/administer-cluster/encrypt-data/
```

```yaml
# deployment.yaml
        env:
        - name: GLOBAL_API_KEY
          valueFrom:
            secretKeyRef:
              name: evolution-secrets
              key: GLOBAL_API_KEY
        - name: POSTGRES_PASSWORD
          valueFrom:
            secretKeyRef:
              name: evolution-secrets
              key: POSTGRES_PASSWORD
```

### HashiCorp Vault

```yaml
# vault-agent-config.hcl
vault {
  address = "https://vault.seudominio.com:8200"
}

auto_auth {
  method {
    type = "kubernetes"
    config = {
      role = "evolution-go"
    }
  }
}

template {
  source = "/vault/configs/.env.tpl"
  destination = "/app/.env"
}
```

---

## Network Security

### Firewall (iptables)

```bash
#!/bin/bash
# firewall-setup.sh

# Default policies
iptables -P INPUT DROP
iptables -P FORWARD DROP
iptables -P OUTPUT ACCEPT

# Loopback
iptables -A INPUT -i lo -j ACCEPT

# Established connections
iptables -A INPUT -m conntrack --ctstate ESTABLISHED,RELATED -j ACCEPT

# SSH with rate limiting
iptables -A INPUT -p tcp --dport 22 -m conntrack --ctstate NEW -m recent --set
iptables -A INPUT -p tcp --dport 22 -m conntrack --ctstate NEW -m recent --update --seconds 60 --hitcount 4 -j DROP
iptables -A INPUT -p tcp --dport 22 -j ACCEPT

# HTTP/HTTPS restricted to the internal network
iptables -A INPUT -p tcp --dport 80 -s 10.0.1.0/24 -j ACCEPT
iptables -A INPUT -p tcp --dport 443 -s 10.0.1.0/24 -j ACCEPT

# Docker network
iptables -A INPUT -s 172.16.0.0/12 -j ACCEPT

# Drop invalid packets
iptables -A INPUT -m conntrack --ctstate INVALID -j DROP

# Save rules
iptables-save > /etc/iptables/rules.v4
```

### UFW (Simpler Alternative)

```bash
sudo apt-get install ufw

# Set defaults
sudo ufw default deny incoming
sudo ufw default allow outgoing

# Allow services
sudo ufw allow 22/tcp   # SSH
sudo ufw allow 80/tcp   # HTTP
sudo ufw allow 443/tcp  # HTTPS

# Enable
sudo ufw enable

# Status
sudo ufw status
```

### Docker Network Isolation

```yaml
networks:
  frontend:
    driver: overlay
    driver_opts:
      encrypted: "true"

  backend:
    driver: overlay
    driver_opts:
      encrypted: "true"
    internal: true  # No external access

services:
  evolution-go:
    networks:
      - frontend
      - backend

  postgres:
    networks:
      - backend  # Internal network only
```

---

## Container Hardening

### Do Not Run as Root

```dockerfile
FROM alpine:3.19.1

RUN addgroup -g 1000 evolution && \
    adduser -D -u 1000 -G evolution evolution

WORKDIR /app
COPY --chown=evolution:evolution server .

USER evolution

ENTRYPOINT ["/app/server"]
```

### Read-Only Filesystem

```yaml
services:
  evolution-go:
    read_only: true
    tmpfs:
      - /tmp
    volumes:
      - evolution_data:/app/dbdata
      - evolution_logs:/app/logs
```

### Security Options

```yaml
services:
  evolution-go:
    security_opt:
      - no-new-privileges:true
      - apparmor:docker-default
      - seccomp:default.json
    cap_drop:
      - ALL
    cap_add:
      - NET_BIND_SERVICE  # Only if required
```

### Resource Limits

```yaml
services:
  evolution-go:
    deploy:
      resources:
        limits:
          cpus: '2.0'
          memory: 2G
          pids: 100
        reservations:
          cpus: '1.0'
          memory: 1G
    ulimits:
      nofile:
        soft: 1024
        hard: 2048
      nproc: 64
```

### Vulnerability Scanning

```bash
# Trivy
trivy image evoapicloud/evolution-go:latest

# Critical vulnerabilities only
trivy image --severity CRITICAL evoapicloud/evolution-go:latest

# Docker Scout
docker scout cves evoapicloud/evolution-go:latest
```

---

## SSL/TLS

### Obtain Certificates (Let's Encrypt)

```bash
# Install Certbot
sudo apt-get install certbot

# Generate a certificate
sudo certbot certonly --standalone -d evolution.seudominio.com

# Certificates are stored in:
# /etc/letsencrypt/live/evolution.seudominio.com/
```

### NGINX Configuration

```nginx
# Redirect HTTP to HTTPS
server {
    listen 80;
    server_name evolution.seudominio.com;
    return 301 https://$server_name$request_uri;
}

# HTTPS
server {
    listen 443 ssl http2;
    server_name evolution.seudominio.com;

    # Certificates
    ssl_certificate /etc/letsencrypt/live/evolution.seudominio.com/fullchain.pem;
    ssl_certificate_key /etc/letsencrypt/live/evolution.seudominio.com/privkey.pem;

    # Protocols and ciphers
    ssl_protocols TLSv1.2 TLSv1.3;
    ssl_ciphers 'ECDHE-ECDSA-AES128-GCM-SHA256:ECDHE-RSA-AES128-GCM-SHA256:ECDHE-ECDSA-AES256-GCM-SHA384:ECDHE-RSA-AES256-GCM-SHA384';
    ssl_prefer_server_ciphers off;

    # HSTS
    add_header Strict-Transport-Security "max-age=31536000; includeSubDomains; preload" always;

    # OCSP stapling
    ssl_stapling on;
    ssl_stapling_verify on;
    ssl_trusted_certificate /etc/letsencrypt/live/evolution.seudominio.com/chain.pem;

    # Security headers
    add_header X-Frame-Options "SAMEORIGIN" always;
    add_header X-Content-Type-Options "nosniff" always;
    add_header X-XSS-Protection "1; mode=block" always;
    add_header Referrer-Policy "no-referrer-when-downgrade" always;

    # Hide server tokens
    server_tokens off;

    location / {
        proxy_pass http://evolution-go:4000;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
        proxy_hide_header X-Powered-By;
    }
}
```

### Automatic Renewal

```bash
# Test renewal
sudo certbot renew --dry-run

# Schedule with cron
sudo crontab -e

# Add this line (daily renewal at 3 AM)
0 3 * * * certbot renew --quiet && systemctl reload nginx
```

---

## Database Security

### PostgreSQL Hardening

```ini
# postgresql.conf

# Require SSL
ssl = on
ssl_cert_file = '/etc/ssl/certs/server.crt'
ssl_key_file = '/etc/ssl/private/server.key'

# Auditing
log_connections = on
log_disconnections = on
log_duration = on
log_statement = 'mod'  # INSERT, UPDATE, DELETE

# Require strong passwords
password_encryption = scram-sha-256
```

```ini
# pg_hba.conf

# SSL only
hostssl evogo_auth evolution 10.0.0.0/8 scram-sha-256
hostssl evogo_users evolution 10.0.0.0/8 scram-sha-256

# Reject connections without SSL
hostnossl all all 0.0.0.0/0 reject
```

### Encrypted Backup

```bash
#!/bin/bash
# backup-encrypted.sh

TIMESTAMP=$(date +%Y%m%d_%H%M%S)
BACKUP_FILE="postgres_${TIMESTAMP}.sql.gz.gpg"

# Dump and encrypt
docker exec postgres pg_dumpall -U postgres | \
  gzip | \
  gpg --symmetric --cipher-algo AES256 --output "/backups/${BACKUP_FILE}"

# Upload to S3 with SSE
aws s3 cp "/backups/${BACKUP_FILE}" \
  "s3://bucket-backup/postgres/${BACKUP_FILE}" \
  --server-side-encryption AES256
```

---

## Secure Backups

### 3-2-1 Strategy

- 3 copies of the data
- 2 different media types
- 1 off-site copy

```bash
#!/bin/bash
# backup-secure.sh

TIMESTAMP=$(date +%Y%m%d_%H%M%S)
BACKUP_DIR="/backups"
S3_BUCKET="s3://backup-bucket"
GPG_KEY="backup@seudominio.com"

# PostgreSQL
docker exec postgres pg_dumpall -U postgres | \
  gzip | \
  gpg --encrypt --recipient $GPG_KEY --output "${BACKUP_DIR}/postgres_${TIMESTAMP}.sql.gz.gpg"

# Volumes
docker run --rm \
  -v evolution_data:/data \
  -v ${BACKUP_DIR}:/backup \
  alpine tar czf - -C /data . | \
  gpg --encrypt --recipient $GPG_KEY --output "${BACKUP_DIR}/evolution_data_${TIMESTAMP}.tar.gz.gpg"

# Upload to S3 with KMS
aws s3 cp "${BACKUP_DIR}/postgres_${TIMESTAMP}.sql.gz.gpg" \
  "${S3_BUCKET}/postgres/" \
  --server-side-encryption aws:kms \
  --ssekms-key-id alias/backup-key

# Cleanup (30 days)
find ${BACKUP_DIR} -name "*.gpg" -mtime +30 -delete
```

---

## Attack Protection

### DDoS Protection

**NGINX rate limiting:**

```nginx
http {
    limit_conn_zone $binary_remote_addr zone=conn_limit:10m;
    limit_conn conn_limit 10;

    limit_req_zone $binary_remote_addr zone=req_limit:10m rate=10r/s;

    server {
        location / {
            limit_req zone=req_limit burst=20 nodelay;
            proxy_pass http://evolution-go:4000;
        }
    }
}
```

**Cloudflare:** Enable DDoS protection in the dashboard.

### SQL Injection

Evolution GO uses GORM (an ORM), which prevents SQL injection by default through prepared statements.

### Brute-Force Protection (Fail2ban)

```bash
sudo apt-get install fail2ban
```

```ini
# /etc/fail2ban/jail.local
[nginx-req-limit]
enabled = true
filter = nginx-req-limit
logpath = /var/log/nginx/error.log
maxretry = 5
findtime = 600
bantime = 3600
```

```ini
# /etc/fail2ban/filter.d/nginx-req-limit.conf
[Definition]
failregex = limiting requests, excess:.* by zone.*client: <HOST>
```

---

## Auditing and Compliance

### LGPD/GDPR

**Right to erasure:**

```sql
CREATE PROCEDURE delete_user_data(user_phone VARCHAR)
LANGUAGE plpgsql
AS $$
BEGIN
    DELETE FROM messages WHERE phone = user_phone;
    DELETE FROM contacts WHERE phone = user_phone;
    DELETE FROM instances WHERE owner_phone = user_phone;

    INSERT INTO audit_log (action, details, timestamp)
    VALUES ('user_data_deleted', user_phone, NOW());

    COMMIT;
END;
$$;
```

**Data retention:**

```sql
-- Delete old messages (30 days)
DELETE FROM messages WHERE timestamp < NOW() - INTERVAL '30 days';
```

### Audit Logging

```yaml
services:
  evolution-go:
    logging:
      driver: "json-file"
      options:
        max-size: "10m"
        max-file: "5"
        labels: "service,environment"
```

---

## Incident Response

### Response Plan

**1. Detection**
- Automated alerts
- Log monitoring
- User reports

**2. Containment**
- Isolate affected systems
- Revoke compromised credentials
- Block malicious IPs
- Capture evidence

**3. Eradication**
- Apply patches
- Update images
- Review audit logs
- Remove backdoors

**4. Recovery**
- Restore from backup
- Validate integrity
- Monitor for 48 hours

**5. Post-Incident**
- Document lessons learned
- Update runbooks
- Train the team

### Forensics

```bash
# Capture container state
docker commit container_suspeito forensics-image
docker save forensics-image > forensics-image.tar

# Collect logs
docker logs container_suspeito > logs_suspeito.txt

# Inspect
docker inspect container_suspeito > inspect_suspeito.json

# Export filesystem
docker export container_suspeito > filesystem_suspeito.tar
```

---

## Security Checklist

### Critical
- [ ] Strong API keys (UUID)
- [ ] HTTPS enabled
- [ ] Secrets stored in a vault/secrets manager
- [ ] Firewall configured
- [ ] Automatic backups working

### Important
- [ ] Containers do not run as root
- [ ] Docker networks isolated
- [ ] Resource limits defined
- [ ] Audit logs enabled
- [ ] Monitoring configured

### Recommended
- [ ] Regular vulnerability scans
- [ ] Incident response plan
- [ ] Backup restore tests
- [ ] Security documentation
- [ ] Team training

---

## Additional Resources

- [OWASP Top 10](https://owasp.org/www-project-top-ten/)
- [CIS Docker Benchmark](https://www.cisecurity.org/benchmark/docker)
- [Kubernetes Security Best Practices](https://kubernetes.io/docs/concepts/security/)
- [NIST Cybersecurity Framework](https://www.nist.gov/cyberframework)

---

**Evolution GO Documentation v1.0**

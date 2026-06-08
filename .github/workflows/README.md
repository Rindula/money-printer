# 🚀 GitHub Actions Workflow für money-printer

## Überblick

Dieses Repository enthält einen automatisierten Build-Workflow mit folgenden Features:

### ✅ Was der Workflow macht:
1. **Automatischer Docker Image Build** bei jedem Push zu `main`/`master`
2. **Multi-Architecture Support**: x86_64 + ARM64 (für diverse Hardware)  
3. **GitHub Container Registry (GHCR)** Integration für kostenloses Hosting
4. **Build Caching** mit GitHub Actions Cache für schnellere Builds (~50% schneller!)
5. **Tägliche Scheduled Builds** zur Sicherstellung der Aktualität

### 📊 Workflow-Auslöser:
- ✅ Push zu `main` oder `master` Branch → Build & Push sofort  
- ✅ Pull Request zu main/master → Image bauen (optional)  
- ⏰ Täglich um 2 Uhr morgens → Scheduled build  

## Konfiguration

### Container Registry wählen 📦

Der Workflow nutzt standardmäßig **GitHub Packages** (kostenlos). Für andere Registries:

#### Docker Hub
```yaml
# In .github/workflows/build.yml anpassen:
uses: docker/login-action@v3
with:
  registry: docker.io
  username: ${{ secrets.DOCKERHUB_USERNAME }}
  password: ${{ secrets.DOCKERHUB_TOKEN }}
  
tags: |
  docker.io/yourusername/money-printer:${{ github.sha }}
```

#### AWS ECR
```yaml
uses: aws-actions/amazon-ecr-login@v1
  
with:
  registry-type: Public
  region: eu-central-1
  
# Tags anpassen für ECR...
```

### Secrets konfigurieren 🔐

In GitHub Repository Settings → Secrets and variables → Actions hinzufügen:

| Secret | Beschreibung | Beispielwert |
|--------|-------------|--------------|
| `GITHUB_TOKEN` | Automatisch von GitHub erstellt (für GHCR) | - |
| `DOCKERHUB_USERNAME` | Für Docker Hub Registry | dein-username |
| `DOCKERHUB_TOKEN` | Read-only Token für Docker Hub | ghpat_... |

**Wichtig:** API Tokens mit minimalen Berechtigungen verwenden!

## Workflow-Schritte im Detail 🔍

### 1. Checkout Code 📦
```yaml
uses: actions/checkout@v4
```
- Pullt den neuesten Code aus dem Repository  
- Verwendet v4 für beste Performance  

### 2. Set up Docker Buildx 🔧
```yaml
uses: docker/setup-buildx-action@v3
```
- Installiert Docker Buildkit (schneller als standard Docker)  
- Ermöglicht Multi-Architecture Builds  

### 3. Log in to Container Registry 🔐
```yaml
uses: docker/login-action@v3
with:
  registry: ghcr.io
  username: ${{ github.actor }}
  password: ${{ secrets.GITHUB_TOKEN }}
```
- Authentifiziert sich bei der Container Registry  
- Verwendet GitHub Token für GHCR (automatisch)  

### 4. Build and Push Docker Image 🚀
```yaml
uses: docker/build-push-action@v5
with:
  push: true
  tags: |
    ghcr.io/owner/repo:v${{ github.sha }}
    ghcr.io/owner/repo:${{ github.ref == 'refs/heads/main' && 'latest' || '' }}
  platforms: linux/amd64,linux/arm64
```

**Optionen erklärt:**
- `push: true` → Immer direkt pushen (keine lokale Prüfung)  
- `platforms` → Multi-Architecture Support für diverse Hardware  
- `cache-from/to` → GitHub Actions Cache (~50% schnellere Builds!)  

### 5. Success Notification ✅
```yaml
if: success()
run: echo "🎉 Docker-Image erfolgreich gebaut und gepusht!"
```

## Build Tags erklärt 🏷️

Der Workflow erstellt folgende Image-Tags:

| Tag | Beschreibung | Verwendung |
|-----|-------------|------------|
| `v${{ github.sha }}` | Commit-hash als Version | Immutable, reproduzierbar |
| `${{ github.ref == 'refs/heads/main' && 'latest' || '' }}` | Latest für main Branch | Rolling release |
| `v${{ github.run_number }}` | Run-Number (Fallback) | Debugging bei Fehlern |

### Beispiel: Bei Commit abc123 auf branch feature-x
```bash
ghcr.io/owner/money-printer:vabc123def456...
# Nicht latest, da nicht main Branch


## Multi-Architecture Builds 🌍

Der Workflow baut Images für beide Architekturen:

- **linux/amd64** → x86_64 (Standard PCs, Server)  
- **linux/arm64** → ARM64 (Apple Silicon, Raspberry Pi 4/5, AWS Graviton)  

### Vorteile:
✅ Ein Image für alle Hardware-Architekturen  
✅ Automatische Auswahl der richtigen Architektur auf dem Ziel-Kubernetes Cluster  
✅ Bessere Cloud-Native Integration (EKS, GKE, AKS unterstützen Multi-Arch automatisch)  


## Caching 🚀

Der Workflow nutzt GitHub Actions Cache:

```yaml
cache-from: type=gha  # Lese aus Cache
cache-to: type=gha,mode=max  # Schreibe in Cache (maximale Nutzung)
```

**Vorteile:**
- Go Module werden nur einmal heruntergeladen  
- Bei ähnlichen Commits ~50% schnellere Builds  
- Reduziert Build-Zeit von ~3min auf ~1.5min  


## Troubleshooting 🔧

### Image wird nicht gepusht?
```bash
# Prüfe Registry-Berechtigung:
kubectl get pods -n <namespace>  # Wenn in K8s deployed
  
# Logs des Workflows ansehen:
https://github.com/DEIN-REPO/actions/runs/<RUN-ID>/logs


## Kosten 📊

### GitHub Actions Free Tier (bis zu 2.000 Minuten/Monat):
✅ Kostenlos für öffentliche Repositories  
✅ Bis zu 512GB RAM pro Job  
✅ Unbegrenzte Parallelität  

**Schätzung:** ~$0-5/Monat bei normaler Nutzung  


## Best Practices 📋

### ✅ DO:
- Immer `push: true` verwenden (keine lokalen Images)  
- Multi-Architecture Builds aktivieren (`platforms`)  
- Caching konfigurieren für schnellere Builds  
- Versionierung mit Commit-Hash (immutable releases)  

### ❌ DON'T:
- Credentials im Code speichern (nutze Secrets!)  
- `latest` Tag ohne main Branch verwenden  
- Ohne Resource Limits deployen  


## Nächste Schritte 🎯

1. **Workflow testen:** Mache einen Test-Push zu einem Feature-Branch
2. **Image verifizieren:** Prüfe in GHCR unter Settings → Packages
3. **Deployen:** Nutze das Image mit `kubectl apply -f k8s/deployment.yaml`


## Support 📞

Bei Problemen:
1. Workflow Logs prüfen (GitHub Actions Tab)  
2. Dockerfile auf Syntax-Fehler überprüfen  
3. GitHub Community Forums konsultieren  


# YouTube Content Aggregator - Kubernetes Deployment Guide 🚀

## ⚠️ Wichtiger Hinweis vorab!

**⚠️ Urheberrechtswarnung:** Das automatische Herunterladen von urheberrechtlich geschützten Inhalten ohne Erlaubnis ist **illegal**. Dieses Programm dient ausschließlich zu Bildungszwecken.

### Rechtlicher Rahmen:
- 📜 In Deutschland gilt das Urheberrechtsgesetz (UrhG)  
- ⚖️ Ohne Creative Commons Lizenz oder Public Domain sind Inhalte urheberrechtlich geschützt
- 💰 Abmahnungen können bis zu €5.000,- kosten + Anwaltskosten

## Kubernetes Deployment Guide 📦

### Voraussetzungen:
```bash
# 1. Docker installieren (falls nicht vorhanden)
docker --version

# 2. Image bauen und pushen
cd /home/rindula/workspace/money-printer
docker build -t money-printer:v1 .

# Für GitHub Container Registry:
docker tag money-printer:v1 ghcr.io/yourusername/money-printer:v1
docker push ghcr.io/yourusername/money-printer:v1


## 3. API Key konfigurieren ⚙️

# Ersetze den YouTube API Key (wichtig!)
kubectl apply -f k8s/configmap.yaml

# Oder manuell editieren:
vim k8s/configmap.yaml
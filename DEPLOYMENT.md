# 🚀 money-printer - Ethisches YouTube Content Aggregator in Go

## ⚠️ Wichtiger rechtlicher Hinweis!

**⚠️ Urheberrechtswarnung:** Das automatische Herunterladen von urheberrechtlich geschützten Inhalten ohne Erlaubnis ist **illegal**. Dieses Programm dient ausschließlich zu Bildungszwecken.

### Rechtliche Rahmenbedingungen:
- 📜 In Deutschland gilt das Urheberrechtsgesetz (UrhG)  
- ⚖️ Ohne Creative Commons Lizenz oder Public Domain sind Inhalte urheberrechtlich geschützt  
- 💰 Abmahnungen können bis zu €5.000,- kosten + Anwaltskosten  

### Ethische Nutzung:
✅ Nur Public Domain oder Creative Commons Inhalte nutzen  
✅ Eigene Content-Erstellung (beste Option!)  
✅ Stock-Footage mit CC-Lizenzen verwenden  


## 📦 Projektübersicht

Dieses Go-Programm demonstriert ethische YouTube Content-Aggregation mit:

1. **Creative Commons Lizenzprüfung** - Nur lizenzierte Inhalte
2. **Attributionspflicht-Management** - Automatische Credits  
3. **Kubernetes Deployment** - Skalierbare Infrastruktur 🚀
4. **GitHub Actions CI/CD** - Automatisierte Builds 🐳


## 🏗️ Architektur

```
┌─────────────────┐     ┌──────────────┐     ┌─────────────────┐
│  YouTube API    │────▶│   Go App     │────▶│   Downloads     │
│  (CC Filter)    │     │  + yt-dlp    │     │   /downloads/   │
└─────────────────┘     └──────────────┘     └─────────────────┘
                              ↓
                    ┌─────────────────┐
                    │ Kubernetes      │
                    │ Deployment      │
                    └─────────────────┘


## 🚀 Schnelleinstieg

### 1. Voraussetzungen prüfen
```bash
# Go installieren (falls nicht vorhanden)
go version

# Docker installieren  
docker --version

# kubectl für Kubernetes-Management
kubectl version --client


## 2. Projekt strukturieren
cd /home/rindula/workspace/money-printer

# Dateien überprüfen:
ls -la
tree .   # Optional, zeigt Verzeichnisstruktur


## 3. Entwicklungsumgebung einrichten (optional)
go mod download
go build -o money-printer ./src/


## 🐳 Docker Image bauen & pushen

### Lokales Bauen für Testing:
```bash
cd /home/rindula/workspace/money-printer
docker build -t money-printer:v1 .
docker run --rm money-printer:v1  # Testlauf


## Push zu GitHub Container Registry (GHCR):
# Für automatische Builds siehe GitHub Actions Workflow unten

### Manuelles Bauen:
```bash
cd /home/rindula/workspace/money-printer
git add .
git commit -m "Update"  
git push origin main  # Triggert automatischen Build


## 🚀 Kubernetes Deployment

### Voraussetzungen:
- kubectl installiert und konfiguriert (kubectl config view)
- Cluster erreichbar (kubectl cluster-info)


## Deployen in Kubernetes:

```bash
# 1. ConfigMap mit API Key erstellen ⚙️
cd /home/rindula/workspace/money-printer/k8s/
vim configmap.yaml  # Ändere YOUTUBE_API_KEY!

# Apply ConfigMap:
kubectl apply -f k8s/configmap.yaml


## 2. Deployment deployen 📦
kubectl apply -f k8s/deployment.yaml


## 3. Service und Ingress 🔌
kubectl apply -f k8s/service.yaml  
kubectl apply -f k8s/ingress.yaml   # Optional für externen Zugriff


## 4. PVC für persistente Daten 💾
kubectl apply -f k8s/pvc.yaml


## Deployment Status prüfen:
kubectl get pods
kubectl describe pod <pod-name>

# Logs anzeigen:
kubectl logs -f deploy/money-printer


## 📊 Monitoring & Logging

### Kubernetes Dashboard (optional):
```bash
helm install dashboard \
  oci://ghcr.io/kubernetes-dashboard/helm-chart/kube-dashboard \
  --namespace=kube-system


## Manuelle Log-Analyse:
kubectl logs -f deploy/money-printer | grep ERROR


## 🔄 Skalierung

### Mehr Replicas hinzufügen:
```bash
vim k8s/deployment.yaml  # Ändere replicas von 3 auf z.B. 10

# Rolling Update auslösen:
kubectl rollout restart deployment/money-printer


## Autoscaling (HPA) - Optional 📈
apiVersion: autoscaling/v2
kind: HorizontalPodAutoscaler
metadata:
  name: money-printer-hpa
spec:
  scaleTargetRef:
    apiVersion: apps/v1
    kind: Deployment
    name: money-printer
  minReplicas: 3
  maxReplicas: 20
  metrics:
  - type: Resource
    resource:
      name: cpu
      targetAverageUtilization: 70


## 🧹 Cleanup

# Alle Ressourcen löschen:
kubectl delete -f k8s/*.yaml


## 🔍 Troubleshooting

### Pod startet nicht?
```bash
kubectl describe pod <pod-name> | grep -A 10 "Error:"
kubectl logs <pod-name> --previous


### Memory Limits erreicht?
# Erhöhe in deployment.yaml:
resources:
  requests:
    memory: "512Mi"
  limits:
    memory: "1Gi"


## 🐳 GitHub Actions CI/CD

Der Workflow automatisiert das Bauen und Pushen des Docker Images.

### Auslöser:
- ✅ Push zu `main` oder `master` Branch → Build & Push sofort  
- ⏰ Täglich um 2 Uhr morgens → Scheduled build  

### Container Registry:
Standardmäßig wird **GitHub Packages (GHCR)** verwendet (kostenlos).

Für andere Registries anpassen in `.github/workflows/build.yml`:
- Docker Hub
- AWS ECR  
- Google Artifact Registry


## 🔐 Secrets konfigurieren

In GitHub Repository Settings → Secrets and variables → Actions hinzufügen:

| Secret | Beschreibung | Beispielwert |
|--------|-------------|--------------|
| `GITHUB_TOKEN` | Automatisch von GitHub erstellt (für GHCR) | - |
| `DOCKERHUB_USERNAME` | Für Docker Hub Registry | dein-username |
| `DOCKERHUB_TOKEN` | Read-only Token für Docker Hub | ghpat_... |


## 📚 Weitere Ressourcen

### Go Programmierung:
- [Go Tour](https://tour.golang.org/) - Interaktives Tutorial  
- [Official Documentation](https://golang.org/doc/)  

### Kubernetes:
- [Kubernetes Docs](https://kubernetes.io/docs/home/)  
- [kubectl Cheat Sheet](https://kubernetes.io/docs/reference/kubectl/cheatsheet/)  


## 📝 Lizenz

Dieses Projekt dient ausschließlich zu Bildungszwecken. Die Nutzung urheberrechtlich geschützter Inhalte ohne Erlaubnis kann zu rechtlichen Konsequenzen führen!


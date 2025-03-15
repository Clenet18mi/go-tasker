# Go-Tasker

Outil CLI puissant pour l'automatisation de tâches système et gestion de backups.

## 🚀 Features

- ✅ Automatisation de backups avec compression
- ✅ Compression de fichiers (gzip, tar, zip)
- ✅ Envoi vers serveur distant via SSH/SCP
- ✅ Multithreading pour performances optimales
- ✅ Planification des tâches avec cron
- ✅ Logs détaillés avec rotation
- ✅ Vérification d'intégrité des backups
- ✅ Configuration YAML

## 📋 Prérequis

- Go 1.21+
- Linux/Unix system
- SSH access (pour upload distant)

## 🔧 Installation

```bash
go mod download
go build -o go-tasker
```

## 🏃 Utilisation

```bash
./go-tasker backup --source /path/to/source --dest /path/to/dest
./go-tasker compress --file /path/to/file --format gzip
./go-tasker upload --file /path/to/file --server user@host:/path
./go-tasker schedule --task backup --cron "0 2 * * *"
```

## 📦 Technologies

- Golang 1.21+
- CLI (cobra)
- Compression (gzip, tar, zip)
- SSH/SCP
- Concurrency (goroutines)
- YAML config

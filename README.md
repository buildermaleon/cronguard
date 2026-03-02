# CronGuard ⏰

<div align="center">

[![Go](https://img.shields.io/badge/Go-1.21+-00ADD8?style=flat&logo=go)](https://golang.org)
[![License](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)
[![API](https://img.shields.io/badge/API-REST-blue.svg)]()

**Monitor for cron jobs with execution history and alerts.**

</div>

## Overview

CronGuard is a robust cron job monitoring system that tracks execution history, detects drift (jobs that stop running), and provides health dashboards. Never miss a failing cron job again.

## Features

| Feature | Description |
|---------|-------------|
| 📊 **Execution History** | Track every cron job execution with output |
| 🔔 **Drift Detection** | Alert when jobs stop running |
| 💔 **Failure Alerts** | Get notified when jobs fail |
| 📈 **Health Dashboard** | View overall job health status |
| ⚡ **REST API** | Full programmatic control |
| 💾 **SQLite Storage** | Reliable local persistence |

## Quick Start

### Installation

```bash
# Build from source
go install github.com/buildermaleon/cronguard@latest

# Or use Docker
docker pull ghcr.io/buildermaleon/cronguard:latest
```

### Run

```bash
# Default port 8080
cronguard --port 8080

# Custom database path
cronguard --db /data/cronguard.db
```

### Add a Cron Job

```bash
curl -X POST http://localhost:8080/api/jobs \
  -H "Content-Type: application/json" \
  -d '{
    "name": "daily-backup",
    "command": "/scripts/backup.sh",
    "schedule": "0 2 * * *"
  }'
```

### Run a Job Manually

```bash
curl -X POST http://localhost:8080/api/jobs/<job_id>/run
```

### Check Health

```bash
curl http://localhost:8080/api/health
```

## API Reference

| Method | Endpoint | Description |
|--------|----------|-------------|
| `GET` | `/api/jobs` | List all jobs |
| `POST` | `/api/jobs` | Add new job |
| `DELETE` | `/api/jobs/:id` | Delete job |
| `POST` | `/api/jobs/:id/run` | Run job manually |
| `GET` | `/api/jobs/:id/status` | Get job status |
| `GET` | `/api/executions` | List executions |
| `GET` | `/api/health` | Health check |

## Environment Variables

| Variable | Default | Description |
|----------|---------|-------------|
| `PORT` | 8080 | Server port |
| `DB` | ./data/cronguard.db | Database path |

## Use Cases

- 🖥️ **Server Monitoring** - Track all your cron jobs in one place
- 🚨 **Incident Response** - Get alerted when critical jobs fail
- 📊 **Performance** - Track job execution times over time
- 🔍 **Debugging** - View full output of failed jobs
- ✅ **Compliance** - Audit trail of all job executions

## Architecture

```
cronguard/
├── main.go       # All-in-one server
├── go.mod
└── go.sum
```

## Performance

- ⚡ Lightweight - minimal resource usage
- 📦 ~10MB binary
- 💨 Sub-millisecond queries

## License

MIT License - see [LICENSE](LICENSE) for details.

---

<div align="center">

Built with 🔥 by [Anvil](https://github.com/buildermaleon)

</div>

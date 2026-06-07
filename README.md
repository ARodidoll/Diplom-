## Stage 1 — OAuth, repos, projects

### Что реализовано
- GitHub OAuth: `/auth/github/login`, `/auth/github/callback`
- JWT в HttpOnly cookie `session`
- Профиль: `GET /api/me`
- Репозитории из GitHub: `GET /api/github/repos`
- Проекты: `GET/POST/DELETE /api/projects`
- PostgreSQL + миграции при старте backend
- Docker Compose: `postgres` + `backend` + `frontend`

### Запуск

1) Скопируй `.env.example` → `.env` и заполни:
- `GITHUB_CLIENT_ID`
- `GITHUB_CLIENT_SECRET`
- `GITHUB_REDIRECT_URL` (по умолчанию ок для локалки)
- `JWT_SECRET`
- `ACCESS_TOKEN_ENC_KEY` (32 символа)

2) Запусти:

```bash
docker compose up --build
```

По умолчанию используется Go-backend. Если хочешь запустить Python-backend:

```bash
docker compose --profile py up --build --scale backend=0
```

3) Открой:
- Frontend: `http://localhost:5173`
- Backend health: `http://localhost:8081/healthz`

## Stage 4 — Monitoring, Auto-Rollback, Observability, Release Management

### Реализовано
- Monitoring engine с окном наблюдения после деплоя (по умолчанию 5 минут).
- Сбор метрик в таблицу metrics: CPU, memory, request rate, error rate, p95 latency, pod restarts, readiness failure.
- Правила деградации:
	- 5xx error rate > 5%
	- p95 latency > 2000 ms
	- pod restarts > 3
	- readiness probe failed
- Auto-rollback через GitOps revert и push при деградации.
- Release management:
	- version и commit_sha в deployments
	- история релизов с rollback_reason и auto_rollback
	- manual rollback: POST /api/deployments/{id}/rollback
- Observability:
	- GET /api/projects/{id}/logs (pod logs через kubectl)
	- GET /api/projects/{id}/metrics
- Kubernetes manifests теперь генерируют ServiceMonitor и HPA.
- Добавлены сервисы monitoring stack в docker-compose:
	- Prometheus (9090)
	- Alertmanager (9093)
	- Grafana (3000)

### Новые ENV переменные
- `PROMETHEUS_URL` (например `http://localhost:9090`)
- `MONITORING_WINDOW_SECONDS` (по умолчанию `300`)
- `MONITORING_INTERVAL_SECONDS` (по умолчанию `30`)
- `MAX_ERROR_RATE_PCT` (по умолчанию `5`)
- `MAX_LATENCY_P95_MS` (по умолчанию `2000`)
- `MAX_POD_RESTARTS` (по умолчанию `3`)
- `SLACK_WEBHOOK_URL` (опционально)
- `SMTP_HOST`, `SMTP_PORT`, `SMTP_USER`, `SMTP_PASS`, `ALERT_EMAIL_FROM`, `ALERT_EMAIL_TO` (опционально)

### Новые API
- `GET /api/projects/{id}/metrics`
- `GET /api/projects/{id}/deployments`
- `POST /api/deployments/{id}/rollback`
- `GET /api/projects/{id}/logs`
- `POST /api/projects/{id}/deploy-target` (настройка remote SSH target)

Тестовый endpoint для QA (по умолчанию выключен):
- `POST /api/projects/{id}/simulate-degradation`
- включается только при `ENABLE_TEST_ENDPOINTS=true`

### UI обновления
- Service Overview: status, version, URL, uptime.
- Metrics Dashboard: CPU, memory, request rate, error rate, latency, restarts.
- Release History: версия, статус, дата, rollback.
- Logs Viewer: подгрузка логов пода по проекту.
- Server Deploy Target: выбор `local_k8s` или `remote_ssh`, ввод `host/user/port` и SSH auth (`password` или `private_key`).

### Remote Deploy (на сервер пользователя)
1. В Dashboard открой проект и в блоке **Server Deploy Target** выбери `remote_ssh`.
2. Заполни `Host/IP`, `SSH Port`, `User` и выбери SSH auth:
	- `password`: укажи `Password`.
	- `private_key`: вставь `Private Key` (и `Key passphrase`, если ключ зашифрован).
3. Если деплой идет не под `root`, можно дополнительно указать `Sudo password`.
4. Нажми **Deploy to Production**.

Backend подключается по SSH к серверу пользователя и выполняет:
- clone/update репозитория на сервере,
- автоустановку `git` и `docker` (если отсутствуют),
- `docker build`,
- `docker run` с `--restart unless-stopped`.

Требования к удаленному серверу:
- открыт SSH-доступ для указанного пользователя,
- входящий доступ к порту приложения (например 8080).

`git` и `docker` backend устанавливает автоматически при деплое (если доступны `apt-get`, `dnf` или `yum` и есть права sudo/root).

### GitHub OAuth settings
- **Homepage URL**: `http://localhost:5173`
- **Authorization callback URL**: `http://localhost:8081/auth/github/callback`


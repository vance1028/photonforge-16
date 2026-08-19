# PhotonForge 光子芯片校准与测量调度后端

PhotonForge 是一个纯 Go 1.26 + PostgreSQL 16 的实验室后端，面向光子芯片测试台管理员、校准操作员和独立测量复核员。系统覆盖测试计划、芯片批次、校准批次、测量作业、探针交接、光学读数、漂移告警、审计追踪和后台调度。

## 启动

```bash
docker compose up -d postgres
go test ./... -count=1
go run ./cmd/server
```

默认数据库连接为 `postgres://photonforge:photonforge@localhost:5432/photonforge_calibration?sslmode=disable`，可通过 `DATABASE_URL` 覆盖。`GET /healthz` 检查进程，`GET /readyz` 检查 PostgreSQL。

开发账号为 `admin / admin123`。`POST /api/auth/login` 创建带过期时间的会话，`GET /api/auth/info` 检查身份与角色，`POST /api/auth/logout` 撤销当前会话。登录、会话持久化、过期、撤销和角色权限均有服务层、数据库和 HTTP 测试。

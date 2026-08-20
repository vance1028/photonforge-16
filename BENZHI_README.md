# BENZHI_README

## 项目说明

- 项目：vance1028/photonforge-16
- 项目用途：PhotonForge 是一个纯 Go 1.26 + PostgreSQL 16 的实验室后端，面向光子芯片测试台管理员、校准操作员和独立测量复核员。系统覆盖测试计划、芯片批次、校准批次、测量作业、探针交接、光学读数、漂移告警、审计追踪和后台调度。
- Go 工具链：`golang:1.26`
- 前端工具链：无

## 标准构建、运行和测试命令

进入容器后执行：

```bash
# 编译
cd '/app' && GOTOOLCHAIN=local go build ./...

# 启动
cd '/app' && GOTOOLCHAIN=local go run ./cmd/server

# 测试
cd '/app' && GOTOOLCHAIN=local go test ./...
```

## Docker 构建和进入容器

```bash
chmod +x build_benzhi_docker.sh
./build_benzhi_docker.sh benzhi-task-196-amd64 linux/amd64
./build_benzhi_docker.sh benzhi-task-196-arm64 linux/arm64
docker run -it benzhi-task-196-amd64:latest
docker run -it --platform linux/arm64 benzhi-task-196-arm64:latest
```

## 题目验证命令

1. 预期退出码 0：`go test ./internal/integration -run "^TestExpiredMeasurementJobCalibrationRunRollsBackOnAuditFailure$" -count=1 -v`
2. 预期退出码 0：`go test -buildvcs=false -count=1 ./...`
3. 预期退出码 0：`GOTOOLCHAIN=local go build -buildvcs=false ./... && GOTOOLCHAIN=local go vet ./...`

## Bug 复现

Bug 现象、触发步骤和完整错误信息见 `BUG_REPRO.md`。

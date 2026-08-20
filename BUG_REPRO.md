# Bug Reproduction

## 包的性质

当前 test_model_fix 保存的是被测模型修复后的结果源码，不是初始含 Bug 源码。要复现原始缺陷，必须检出下面固定的 parent SHA；不要在当前修复结果源码上期待重新出现修复前失败。生成系统使用的可信验证补丁和完整验证日志仅在本地留存，不提交到结果分支。

## 问题现象

批量拒绝过期测量任务时，处理到某条审计写入失败，接口返回错误，但前面几项任务已经变成 rejected，形成半提交。请修复批处理原子性，让同批状态变更和审计整体提交或整体回滚。测试代码保持原样，禁止跳测、删除断言或降低检查强度。

## 含 Bug 版本

- 仓库：vance1028/photonforge-16
- 仓库地址：https://github.com/vance1028/photonforge-16.git
- parent SHA：160a0ae39fa9ecea22cbbad9df82c0101f872464

## 复现步骤

```bash
git clone -- https://github.com/vance1028/photonforge-16.git bug-repro
cd bug-repro
git checkout --detach 160a0ae39fa9ecea22cbbad9df82c0101f872464
go test ./internal/integration -run "^TestExpiredMeasurementJobCalibrationRunRollsBackOnAuditFailure$" -count=1 -v
```

## 双架构完整错误信息

### linux/amd64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./internal/integration -run "^TestExpiredMeasurementJobCalibrationRunRollsBackOnAuditFailure$" -count=1 -v
=== RUN   TestExpiredMeasurementJobCalibrationRunRollsBackOnAuditFailure
    expiry_atomicity_test.go:42: partially updated measurement_jobs=2
--- FAIL: TestExpiredMeasurementJobCalibrationRunRollsBackOnAuditFailure (0.55s)
FAIL
FAIL	photonforge-calibration/internal/integration	0.550s
FAIL

```

stderr：

```text
warning: internal/integration/expiry_atomicity_test.go has type 100755, expected 100644
warning: internal/integration/expiry_atomicity_test.go has type 100755, expected 100644

```

### linux/arm64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./internal/integration -run "^TestExpiredMeasurementJobCalibrationRunRollsBackOnAuditFailure$" -count=1 -v
=== RUN   TestExpiredMeasurementJobCalibrationRunRollsBackOnAuditFailure
    expiry_atomicity_test.go:42: partially updated measurement_jobs=2
--- FAIL: TestExpiredMeasurementJobCalibrationRunRollsBackOnAuditFailure (0.46s)
FAIL
FAIL	photonforge-calibration/internal/integration	0.644s
FAIL

```

stderr：

```text
warning: internal/integration/expiry_atomicity_test.go has type 100755, expected 100644
warning: internal/integration/expiry_atomicity_test.go has type 100755, expected 100644

```

## 通过条件

修复后，题面中的测量业务不变量必须成立，失败请求不得留下部分状态；同一定向命令在含 Bug 基线上失败、在 gold 修复后通过，相关包与全量回归均通过。不得删除或跳过测试、降低断言强度，或绕开目标逻辑使验证转绿。
相关包 ./internal/integration、全量 go test ./... -count=1、go vet ./... 和 go build ./... 均通过。

# agent-sidecar

[![CI](https://github.com/fangyunok/agent-sidecar/actions/workflows/ci.yml/badge.svg)](https://github.com/fangyunok/agent-sidecar/actions/workflows/ci.yml)

一次审校跑慢了，整批任务的延迟有多高？有多少次运行找不到证据？**agent-sidecar** 递归读取 [Claim Studio](https://github.com/fangyunok/claim-studio) 保存的 `audit_bundle.json`，用 Go 标准库汇总延迟、Token 用量、引用和问题类型。可以离线运行，无需模型或 API 密钥。

A Go CLI for turning saved audit runs into a Markdown report or structured JSON. One malformed file is reported separately so the remaining runs can still be inspected.

[查看输入样例](testdata/sample_runs/01-ok-agent/audit_bundle.json) · [读取与校验](internal/ingest/ingest.go) · [聚合逻辑](internal/metrics/metrics.go) · [报告格式](internal/report/markdown.go)

## 跑一份示例报告

准备 Go 1.22 或更高版本，克隆仓库后运行样例。

```bash
git clone https://github.com/fangyunok/agent-sidecar.git
cd agent-sidecar
go run ./cmd/aggregator --input testdata/sample_runs --title "Audit summary"
```

[样例目录](testdata/sample_runs)包含四次模拟运行和一个特意损坏的文件。可以用以下结果核对输出。

| 指标 | 预期结果 | 如何读数 |
| --- | --- | --- |
| 读取结果 | 4 条有效，1 条异常 | [损坏的 JSON](testdata/sample_runs/05-malformed/audit_bundle.json) 出现在 `Ingest problems` 中，不计入分母 |
| 运行状态 | 2 次待审核、1 次证据不足、1 次模型错误 | 保留失败的运行，便于排查 |
| 规则通过率 | 2/4，即 50% | 统计 `revised_checks.passed`，人工审核次数由 `reviewed` 单独记录 |
| 整次运行耗时 | P50 为 9,800 ms，P99 为 20,100 ms | [最近秩法](internal/metrics/percentile.go)取排好序的第 2 和第 4 个值 |
| Token 用量 | 输入 5,970，输出 1,345 | 仅统计至少一项用量大于零的记录 |

这四条样例用于核验计算方式。评估真实延迟分布时，请换成自己的运行目录并检查样本量。

## 接入自己的审校记录

```bash
go build -o agent-sidecar ./cmd/aggregator
./agent-sidecar --input ../claim-studio/runs --format md > audit-summary.md
./agent-sidecar --input ../claim-studio/runs --format json > audit-report.json
```

报告同时给出全局结果和按审核包 `strategy` 分组的结果。样例中 `agent` 的规则通过数为 1/3，`rag` 为 1/1，人工审核数合计为 1。JSON 的 `summary.by_strategy` 提供各组分母、审核数、有效计时数和延迟分位数。未提供策略的记录归入 `unspecified`。

分组反映不同运行记录的分布。比较模型或检索组件时，应固定查询集、模型配置等条件，按相同用例配对后再判断变化。

- **Markdown** 适合在 CI 中阅读，`--title` 自定义标题。发布前检查报告中的目录和异常路径。
- **JSON** 包含 `header`、`scan` 和 `summary`。`scan.loaded` 可能含原始文案及修订内容，对外展示汇总数据时只提取 `summary`。
- **读取异常** 会记录在 `scan.problems`。需要严格校验的 CI 应检查异常列表和 `summary.run_count`，单个文件出错时命令仍可成功退出。

### 统计口径

`run_id` 和 `status` 必填。延迟只统计正值，步骤延迟会合并所有运行中的有效步骤。引用和问题的均值只以含 `proposal` 的记录为分母。字段定义可对照 [Go 输入结构](internal/ingest/ingest.go) 与 [Python 审核包](https://github.com/fangyunok/claim-studio/blob/main/src/growth_agent/audit.py)。

### Docker 与测试

容器以非 root 用户运行。下面的示例将样例目录以只读方式挂载。

```bash
docker build -t agent-sidecar:dev .
docker run --rm -v "$PWD/testdata/sample_runs:/runs:ro" agent-sidecar:dev --input /runs --format json
```

```bash
go test ./...
go vet ./...
```

[CI](.github/workflows/ci.yml) 在 Go 1.22 和 1.23 上运行竞态检测及两种输出格式的冒烟检查。另见 [Makefile](Makefile)、[架构](docs/ARCHITECTURE.md)、[后续计划](docs/STATE.md) 和 [MIT 许可证](LICENSE)。

# eiker-company-update

企业名称·拉新服务

## 技术栈

- Dapr v1.17.0
- Go 1.26.0

## 职责

接收 4 种拉新来源（基础拉新、用户拉新、业务拉新、公司拉新），统一生成任务单，通过 Dapr Workflow 执行多步骤拉新流程。

## Dapr 服务调用方法

| 方法 | 说明 |
|------|------|
| `create-task` | 创建拉新任务 |
| `query-task` | 查询任务状态 |

## 运行

```bash
dapr run --app-id eiker-company-update --app-protocol grpc --app-port 50010 -- go run main.go
```

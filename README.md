# 数据归档服务（Data Archiving Service）

纯 Go 标准库实现的数据归档服务，提供归档策略、存储位置、归档任务、归档记录、恢复任务与保留规则等能力，支持将数据按策略归档至冷存储并可恢复。零第三方依赖，开箱即跑。

## 运行方式

```bash
cd origin
go run ./cmd/server
# 默认监听 :8080，可用 PORT / ADDR / MAX_PAGE_SIZE / LOG_LEVEL 环境变量覆盖
```

## 目录结构

```
origin/
├── cmd/server/main.go        # 入口
├── internal/
│   ├── app/                  # 依赖装配
│   ├── config/               # 环境变量配置
│   ├── model/                # 领域模型（6 实体）
│   ├── store/                # Store 接口 + 内存实现
│   ├── service/              # 业务逻辑 + 状态机 + 统计
│   └── handler/              # 路由 + 中间件
└── pkg/                      # httpx / idgen / logger
```

## API 一览

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/api/policies` | 创建归档策略 |
| GET | `/api/policies` | 分页查询策略（keyword/enabled） |
| GET | `/api/policies/{id}` | 获取策略 |
| PUT | `/api/policies/{id}` | 更新策略 |
| DELETE | `/api/policies/{id}` | 删除策略 |
| POST | `/api/buckets` | 创建存储位置 |
| GET | `/api/buckets` | 分页查询存储位置（type/keyword） |
| GET | `/api/buckets/{id}` | 获取存储位置 |
| PUT | `/api/buckets/{id}` | 更新存储位置 |
| DELETE | `/api/buckets/{id}` | 删除存储位置 |
| POST | `/api/tasks` | 创建归档任务 |
| GET | `/api/tasks` | 分页查询归档任务（policy_id/status） |
| GET | `/api/tasks/{id}` | 获取归档任务 |
| POST | `/api/tasks/{id}/transition` | 推进任务状态机（pending→running→success/failed） |
| POST | `/api/tasks/{id}/complete` | 完成任务并写入归档记录 |
| DELETE | `/api/tasks/{id}` | 删除归档任务 |
| GET | `/api/records` | 分页查询归档记录（task_id/source_id） |
| GET | `/api/records/{id}` | 获取归档记录 |
| DELETE | `/api/records/{id}` | 删除归档记录 |
| POST | `/api/restores` | 创建恢复任务 |
| GET | `/api/restores` | 分页查询恢复任务 |
| GET | `/api/restores/{id}` | 获取恢复任务 |
| POST | `/api/restores/{id}/transition` | 推进恢复状态机 |
| DELETE | `/api/restores/{id}` | 删除恢复任务 |
| POST | `/api/retention-rules` | 创建保留规则 |
| GET | `/api/retention-rules` | 分页查询保留规则 |
| GET | `/api/retention-rules/{id}` | 获取保留规则 |
| PUT | `/api/retention-rules/{id}` | 更新保留规则 |
| DELETE | `/api/retention-rules/{id}` | 删除保留规则 |
| GET | `/api/stats/overview` | 全局统计概览 |

## 统一响应

```json
{"code":0,"message":"ok","data":{...}}
```

## 核心业务闭环

1. 创建归档策略（`POST /api/policies`）与存储位置（`POST /api/buckets`）。
2. 基于策略创建归档任务（`POST /api/tasks`），初始为 `pending`。
3. 通过 `POST /api/tasks/{id}/transition` 推进 `running`，再调用 `POST /api/tasks/{id}/complete` 写入归档记录并置为 `success`。
4. 需要取回数据时，创建恢复任务（`POST /api/restores`），推进状态机直至 `success`。
5. 配置保留规则（`POST /api/retention-rules`），查询 `GET /api/stats/overview` 查看全局统计。

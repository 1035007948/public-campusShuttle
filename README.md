# Shuttle Bus Management System

校园班车管理系统 - Go后端REST API服务

## 项目概述

这是一个面向校园班车管理的后端系统，核心功能包括：
- 班车线路管理
- 候车站点管理
- 排队人数预测
- 临时加车安排
- 容量异常检测
- 统计聚合分析
- 审计日志追踪

## 技术栈

- **语言**: Go 1.21+
- **框架**: Gin
- **ORM**: Gorm
- **数据库**: SQLite

## 快速开始

### 1. 安装依赖

```bash
go mod tidy
```

### 2. 初始化数据库

```bash
# 初始化数据库并导入seed数据
go run src/scripts/init_db.go
```

或者设置自定义数据库路径：
```bash
```

### 3. 启动服务

```bash
# 默认端口8080
go run src/main.go
```

自定义端口：
```bash
PORT=9000 go run src/main.go
```

### 4. 运行测试

```bash
# 运行单元测试
go test ./src/...

# 运行并显示详细输出
go test -v ./src/...
```

## API接口列表

### 班车线路管理 (8个接口)
| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /api/v1/routes | 创建线路 |
| GET | /api/v1/routes | 列表查询 |
| GET | /api/v1/routes/:id | 获取详情 |
| PUT | /api/v1/routes/:id | 更新线路 |
| DELETE | /api/v1/routes/:id | 删除线路 |

### 候车站点管理 (6个接口)
| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /api/v1/stations | 创建站点 |
| POST | /api/v1/stations/import | 批量导入 |
| GET | /api/v1/stations | 列表查询 |
| GET | /api/v1/stations/route/:routeID | 按线路查询 |
| PUT | /api/v1/stations/:id | 更新站点 |
| DELETE | /api/v1/stations/:id | 删除站点 |

### 车辆容量管理 (5个接口)
| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /api/v1/vehicle-capacities | 创建车辆容量 |
| GET | /api/v1/vehicle-capacities | 列表查询 |
| GET | /api/v1/vehicle-capacities/:id | 获取详情 |
| PUT | /api/v1/vehicle-capacities/:id | 更新 |
| DELETE | /api/v1/vehicle-capacities/:id | 删除 |

### 排队人数管理 (6个接口)
| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /api/v1/queue-counts | 记录排队人数 |
| GET | /api/v1/queue-counts | 列表查询 |
| GET | /api/v1/queue-counts/station/:stationID | 按站点查询 |
| GET | /api/v1/queue-counts/:id | 获取详情 |
| PUT | /api/v1/queue-counts/:id | 更新 |
| DELETE | /api/v1/queue-counts/:id | 删除 |

### 临时加车管理 (3个接口)
| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /api/v1/temporary-vehicles | 创建临时加车 |
| GET | /api/v1/temporary-vehicles | 列表查询 |
| PUT | /api/v1/temporary-vehicles/:id | 更新 |

### 发车时刻管理 (6个接口)
| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /api/v1/departure-times | 创建发车时刻 |
| GET | /api/v1/departure-times | 列表查询 |
| GET | /api/v1/departure-times/route/:routeID | 按线路查询 |
| GET | /api/v1/departure-times/:id | 获取详情 |
| PUT | /api/v1/departure-times/:id | 更新 |
| DELETE | /api/v1/departure-times/:id | 删除 |

### 乘车反馈管理 (4个接口)
| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /api/v1/ride-feedbacks | 创建反馈 |
| GET | /api/v1/ride-feedbacks | 列表查询 |
| PUT | /api/v1/ride-feedbacks/:id | 更新 |
| DELETE | /api/v1/ride-feedbacks/:id | 删除 |

### 规则配置管理 (6个接口)
| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /api/v1/rule-configs | 创建规则 |
| GET | /api/v1/rule-configs | 列表查询 |
| GET | /api/v1/rule-configs/active | 获取生效规则 |
| GET | /api/v1/rule-configs/:id | 获取详情 |
| PUT | /api/v1/rule-configs/:id | 更新 |
| DELETE | /api/v1/rule-configs/:id | 删除 |

### 领域服务 (3个接口)
| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /api/v1/domain/predict-queue | 预测站点排队 |
| POST | /api/v1/domain/additional-vehicle-suggestion | 计算加车建议 |
| POST | /api/v1/domain/check-capacity | 检查容量异常 |

### 统计聚合 (2个接口)
| 方法 | 路径 | 说明 |
|------|------|------|
| GET | /api/v1/statistics/waiting-time | 平均候车时长统计 |
| GET | /api/v1/statistics/load-rate | 满载率统计 |

### 排队快照 (4个接口)
| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /api/v1/snapshots | 创建快照 |
| GET | /api/v1/snapshots | 列表查询 |
| GET | /api/v1/snapshots/station/:stationID | 按站点查询 |
| GET | /api/v1/snapshots/date-range | 按日期范围查询 |

### 异常事件管理 (3个接口)
| 方法 | 路径 | 说明 |
|------|------|------|
| GET | /api/v1/exceptions | 列表查询 |
| GET | /api/v1/exceptions/pending | 待处理异常 |
| PUT | /api/v1/exceptions/:id/handle | 处理异常 |

### 状态流转 (2个接口)
| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /api/v1/transitions | 状态变更 |
| GET | /api/v1/transitions/history | 流转历史 |

### 审计日志 (4个接口)
| 方法 | 路径 | 说明 |
|------|------|------|
| GET | /api/v1/audit-logs | 列表查询 |
| GET | /api/v1/audit-logs/entity | 按实体查询 |
| GET | /api/v1/audit-logs/batch/:batchID | 按批次查询 |
| GET | /api/v1/audit-logs/date-range | 按日期范围查询 |

## 业务规则

1. **加车建议计算**: 根据站点排队人数、车辆容量、发车间隔和历史满载率计算加车建议
2. **超容量异常判定**: 当排队人数超过容量时，自动进入异常队列，记录触发字段、阈值、处理人和处理时限
3. **数据一致性校验**: 预测站点排队前必须校验班车线路、候车站点和排队人数之间的一致性，缺少关键字段时只允许保存草稿
4. **聚合统计**: 平均候车时长、满载率和加车命中率按日/批次/责任角色聚合，支持查看明细来源
5. **状态流转限制**: 草稿→待复核→待补充→已确认→已归档→已驳回，驳回必须填写原因

## Seed数据说明

系统包含40+条seed数据，覆盖以下状态：
- 正常状态 (confirmed, active, recorded)
- 待审核状态 (pending_review)
- 待补充状态 (pending_supplement)
- 已归档状态 (archived)
- 已驳回状态 (rejected)

## 测试样本

使用 tests/api_examples.http 文件进行接口测试，可导入到 VS Code 的 REST Client 插件或使用 curl 命令。

样本：
```bash
# 健康检查
curl http://localhost:8080/health

# 创建线路
curl -X POST http://localhost:8080/api/v1/routes \
  -H "Content-Type: application/json" \
  -H "X-Operator: admin" \
  -d '{"code":"R010","name":"测试线路","status":"draft"}'

# 预测排队
curl -X POST http://localhost:8080/api/v1/domain/predict-queue \
  -H "Content-Type: application/json" \
  -d '{"route_id":1,"station_id":1,"target_hour":9}'
```

## 数据库文件

```bash
```

## 环境变量

| 变量 | 说明 | 默认值 |
|------|------|--------|
| PORT | 服务端口 | 8080 |

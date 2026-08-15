# Log Alert Platform - 日志聚合与告警分析平台

面向微服务架构团队的日志集中管理和异常告警平台。

## 功能特性

### 日志采集
- **HTTP推送**: 各服务通过POST请求批量推送日志，支持高并发写入
- **文件Tail模式**: 平台主动拉取远程日志文件增量内容，记录断点位置

### 日志解析
- **正则表达式提取**: 自定义正则，命名捕获组映射为字段
- **JSON格式直接解析**: 自动解析JSON日志为结构化字段
- **分隔符切割**: 指定分隔符和各列含义
- **解析失败处理**: 保留原始文本并标记，支持后续重新解析

### 全文搜索
- 关键词搜索
- 字段精确匹配 (如 level:ERROR)
- 时间范围过滤
- 多条件AND/OR组合
- 按时间倒序分页返回
- 搜索结果高亮

### 实时日志流
- 选择应用后进入实时流模式
- 支持暂停/继续，暂停期间日志不丢失
- 支持在实时流上叠加过滤条件
- 类似终端 tail -f 的体验

### 告警规则引擎
- **关键词匹配规则**: 日志中出现指定关键词时触发告警
- **频率阈值规则**: 指定时间窗口内日志出现次数超过阈值时触发
- 按应用和环境维度隔离
- 支持启用/禁用切换
- 修改后实时生效无需重启

### 告警通知
- WebSocket实时推送到管理界面，右上角弹出通知卡片
- Webhook推送到外部URL，按规则维度配置
- 告警去重：同一规则对同一应用在抑制窗口内只发送一次
- 告警升级：频率持续上升超过升级阈值时发送升级通知

### 日志留存策略
- 按应用维度配置留存天数
- 过期日志自动清理
- 清理任务在低峰时段执行
- 清理统计信息可查看

## 技术栈

### 后端
- Go 1.21
- Echo v4 Web框架
- PostgreSQL 数据库
- Gorilla WebSocket

### 前端
- Svelte 4
- Vite
- Chart.js
- svelte-routing

## 快速开始

### 使用 Docker Compose (推荐)

```bash
# 启动所有服务
docker-compose up -d

# 查看日志
docker-compose logs -f
```

启动后访问:
- 前端界面: http://localhost:5173
- 后端API: http://localhost:8080

### 手动启动

#### 后端
```bash
cd backend
go mod download
go run main.go
```

#### 前端
```bash
cd frontend
npm install
npm run dev
```

## API 使用示例

### 推送日志
```bash
curl -X POST http://localhost:8080/api/logs/push \
  -H "Content-Type: application/json" \
  -d '{
    "application_id": "your-app-id",
    "environment": "prod",
    "logs": [
      {
        "level": "INFO",
        "message": "User login successful",
        "timestamp": "2024-01-15T10:30:00Z"
      }
    ]
  }'
```

### 搜索日志
```bash
curl "http://localhost:8080/api/logs/search?query=error&level=ERROR&page=1&page_size=50"
```

## 项目结构

```
log-alert/
├── backend/
│   ├── config/          # 数据库配置
│   ├── handlers/        # HTTP处理器
│   ├── models/          # 数据模型
│   ├── services/        # 业务逻辑层
│   ├── scripts/         # 数据库初始化脚本
│   ├── main.go          # 入口文件
│   ├── go.mod
│   └── Dockerfile
├── frontend/
│   ├── src/
│   │   ├── components/  # 组件
│   │   └── pages/       # 页面组件
│   ├── App.svelte
│   ├── main.js
│   ├── package.json
│   ├── vite.config.js
│   └── Dockerfile
└── docker-compose.yml
```

## 数据库表说明

| 表名 | 说明 |
|------|------|
| applications | 应用信息 |
| parse_rules | 解析规则配置 |
| retention_policies | 留存策略配置 |
| logs | 日志数据 |
| alert_rules | 告警规则配置 |
| alert_history | 告警历史记录 |
| file_tail_positions | 文件读取位置记录 |
| cleanup_stats | 清理统计信息 |

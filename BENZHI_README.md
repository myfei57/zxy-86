基于 Go 实现的 UHTLine UHT 乳品灭菌与无菌灌装控制平台项目，一款后端服务，完成温度落盘、升温门控、灭菌确认、无菌进料、CIP 温度确认、停机顺序、保温管闩锁、传感器映射与流量标定。

## 运行

```sh
go build -mod=vendor ./...
./uhtline
```

默认监听 `127.0.0.1:8080`，可用 `-addr` 调整监听地址，`-store` 调整数据文件，`-web` 调整前端页面目录。

## 接口

- `GET /health`
- `GET /api/state`
- `POST /api/uht/ramp`
- `POST /api/uht/confirm`
- `POST /api/aseptic/fill`
- `POST /api/cip/start`
- `POST /api/hold/reset`
- `POST /api/stop`
- `POST /api/emergency`
- `POST /api/shutdown`
- `POST /api/sensors/swap`
- `POST /api/flow/recalibrate`
- `POST /api/cycle/recover`
- `POST /api/tank/inlet`
- `POST /api/maintain`
- `GET /api/telemetry`
- `GET /api/events`
- `GET /api/alarms`
- `GET /api/report`
- `GET /api/audit`
- `GET /api/summary`
- `GET /api/history`
- `GET /api/simulate`
- `GET /api/selftest`
- `GET /api/version`

前端页面：`/`（总览）、`/uht`（灭菌段）、`/tanks`（无菌罐）、`/cleaning`（清洗）、`/alarms`（告警与审计）。

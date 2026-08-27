基于 Go 实现的沥青拌合站调度 Web 项目，一款后端服务，处理热仓称量设定、出站指令与拌合批次状态流转。

# AsphaltMix Plant

沥青拌合站 / 热仓称量指令扇出投递

Read `PROJECT.md` for the product scope, who uses it, and what the records mean. This is not a generic CMS.

## Run

```bash
set GOTOOLCHAIN=local
set CGO_ENABLED=0
go test ./... -count=1
go run ./cmd/server -addr 127.0.0.1:8080 -db ./data.sqlite
go run ./cmd/seed -db ./data.sqlite
```

Open http://127.0.0.1:8080/ for the console.

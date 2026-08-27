基于 Go 实现的窑炉辊道烧成与温控平台项目，一款后端服务，完成窑温曲线落盘、辊道启动门控、燃烧器点火顺序、施釉烘干联动、进窑间距确认与窑区映射刷新。

## 功能

- 辊道启动前窑温先落盘，服务重启后恢复最新温度曲线，禁止按旧曲线烧制。
- 燃烧器点火先建立助燃风再开燃气，熄火告警复位后点火联锁释放。
- 坯体烘干完成后才允许施釉，釉浆密度重标定后涂层厚度跟随新基线。
- 窑口间距确认后才送料，窑段延长后分区传感器映射自动刷新。
- 停窑先关闭燃烧器再停止排烟风机，避免窑内正压喷热气。
- 内置控制台 API 与前端页面：总览、操作、记录查询。

## 构建与运行

依赖 vendor 离线目录，构建时使用 -mod=vendor：

    go build -mod=vendor ./...
    go test -mod=vendor ./...
    go vet -mod=vendor ./...

启动服务：

    go run -mod=vendor ./cmd/kilnfiring -addr 127.0.0.1:8090 -data data -web web

浏览器访问 http://127.0.0.1:8090/ 查看总览页，/operations.html 为操作页，/records.html 为记录查询页。

## API 摘要

- GET /api/state 实时状态。
- POST /api/temp/curve 设置并落盘温度曲线。
- POST /api/roller/start 启动辊道。
- POST /api/burner/air 建立助燃风。
- POST /api/burner/ignite 点火。
- POST /api/glaze/start 施釉。
- POST /api/conv/feed 送料。
- POST /api/kiln/extend 延长窑段。
- POST /api/shutdown 停窑。

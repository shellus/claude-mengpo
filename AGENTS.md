# 维护说明

入口为 main.go，使用 Go 1.25+ 标准库，无常驻服务。使用 go run . scan 预览，go build . 构建。

提交前执行 go fmt ./...、go test ./... 和 go vet ./...。测试使用临时配置目录与模拟认证函数，禁止操作开发者的登录状态。reset.go 处理本地配置与报告，desktop.go 处理平台卸载。仅处理 USAGE.md 列出的文件、目录与注册项。扩展范围时同步补充预览、保护路径与失败场景测试。

发布时从干净的提交执行 python release.py vX.Y.Z，核对 dist 下的六个归档和 SHA256SUMS，再发布同名标签。

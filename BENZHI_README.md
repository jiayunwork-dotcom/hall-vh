# hall-vh — 霍尔电压核算命令行工具

hall-vh 是霍尔效应核算命令行工具：给定薄膜样品的电流、磁感应强度、厚度与载流子浓度（或霍尔系数）及类型，按 VH = I·B/(n·q·t) 算出霍尔电压、霍尔系数与载流子类型，并可在给出宽度/电导率时输出霍尔电场与迁移率。纯标准库，无网络依赖，无 cgo。

## 构建 / 运行 / 测试

```text
go build ./...
go run . voltage example/n-gaas.json   # CLI：核算 n-GaAs 算例，打印 VH、RH、载流子类型
go test ./...                           # 单元测试（material / hall / cli）
```

## 评测镜像

本目录评测专用文件（勿覆盖项目自带 Dockerfile/README）：

- `benzhi.Dockerfile`
- `build_benzhi_docker.sh`
- `BENZHI_README.md`（本文件）

两种架构都要构建并进容器验证：

```bash
chmod +x build_benzhi_docker.sh
./build_benzhi_docker.sh <image-name> linux/arm64
./build_benzhi_docker.sh <image-name> linux/amd64
docker run -it <image-name>:latest
```

进容器后运行 `go build ./... && go test ./...`，再用 `go run . voltage example/n-gaas.json` 验证 CLI 输出 VH ≈ −62.4 mV、RH ≈ −6.24×10⁻³ m³/C、载流子类型为 electron (n-type)。

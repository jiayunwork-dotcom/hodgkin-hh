# hodgkin-hh

hodgkin-hh 是 Hodgkin–Huxley 膜电位核算：给定膜电容、钠/钾最大电导、漏电导与钳位电流，用固定步长积分出 V(t) 与门控 m/h/n，并按 0 mV 过零判定是否发出动作电位。纯标准库，无网络依赖，无 cgo。

## 构建 / 运行 / 测试

```text
go build ./...
go run . -trace example/squid-axon.json   # 积分算例并打印尖峰判定
go run . -http :8080                       # Web 控制台
go test ./...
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

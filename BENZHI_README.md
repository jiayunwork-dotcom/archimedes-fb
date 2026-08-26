# Go 浮力核算：常驻 HTTP POST /api/buoy，阿基米德浮力，吃水与沉浮。

阿基米德浮力与吃水核算。用户给出物体体积/质量/重心高度、流体密度和柱体水线面积，后端给出浮力、是否漂浮以及平衡吃水。必须同时成立：F_b=ρ_f g V_disp、ρ_body<ρ_f 时漂浮且 V_disp=m/ρ_f、全浸时 V_disp=外形体积且若仍 F_b<mg 则下沉、吃水超出型深要标搁浅或全浸。交叉须同时成立：ρ_f 加倍（仍漂浮），吃水减半。m 加倍，漂浮时吃水加倍，直到全浸。ρ_body=ρ_f ⇒ 中性悬浮、任意深度 F_b=mg。V_disp 不得超过外形体积。

## 构建 / 运行 / 测试

```text
go build ./...
go run .
./archimedes-fb buoy example/timber.json
./archimedes-fb draft example/timber.json
go test ./...
```

无参数启动常驻 HTTP（:8080）。`GET /health`；`POST /api/buoy`、`POST /api/draft`。

## 评测镜像

本目录评测专用文件（勿覆盖项目自带 Dockerfile/README）：

- `benzhi.Dockerfile`
- `build_benzhi_docker.sh`
- `BENZHI_README.md`（本文件）

```bash
chmod +x build_benzhi_docker.sh
./build_benzhi_docker.sh <image-name> linux/arm64
./build_benzhi_docker.sh <image-name> linux/amd64
docker run -d -P --name archimedes-fb-b14 <image-name>:latest
curl -sS http://127.0.0.1:$(docker port archimedes-fb-b14 8080/tcp | sed 's/.*://')/health
docker rm -f archimedes-fb-b14
```

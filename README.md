# archimedes-fb

archimedes-fb 核算阿基米德浮力与棱柱吃水。给定物体密度或质量、几何体积、流体密度，以及柱体水线面积与型深，它算出浮力 F_b、沉浮状态（漂浮 / 中性 / 下沉）和平衡吃水。这不是船舶大倾角稳性产品，也不做毛细管或货运单据。

内核同时守住这些关系：浮力 F_b = ρ_f · g · V_disp（g 取 9.81 m/s²）；物体密度低于流体时漂浮，排水体积 V_disp = m / ρ_f；密度相等时中性悬浮，任意深度 F_b = m g；密度高于流体时下沉，排水体积封顶为外形体积，状态为 sunk，而不是把吃水写成型深的漂浮。棱柱水线面积为常数时吃水 T = V_disp / A_wl，干舷 = 型深 − T。若漂浮所需吃水超过型深，标记全浸或搁浅，且 V_disp 不得超过外形体积。空气中称重减去水中称重等于 F_b。流体密度加倍且仍漂浮时吃水减半；质量加倍时漂浮吃水加倍，直到全浸。

流体密度必须由调用方给出，不会把空气密度当成默认流体。密度、体积、水线面积、型深或质量不大于 0 时直接报错。

## 用法

无参数启动常驻 HTTP（监听 :8080）：

```bash
go build -o archimedes-fb .
./archimedes-fb
```

CLI 读 JSON 算例：

```bash
./archimedes-fb buoy example/timber.json
./archimedes-fb draft example/timber.json
```

`example/timber.json` 是一块密度低于水的木材棱柱：密度 600 kg/m³、流体 1000 kg/m³、水线面积 2 m²、型深 1 m、体积 2 m³。吃水应小于型深。

JSON 字段用下划线命名，例如 `fluid_density`、`waterline_area`、`moulded_depth`。

### HTTP

| 路由 | 方法 | 说明 |
|------|------|------|
| `/health` | GET | 健康检查 |
| `/api/buoy` | POST | 密度+体积或质量 → 浮力、状态、排水体积 |
| `/api/draft` | POST | 棱柱几何+质量 → 吃水、干舷、是否全浸、状态 |

非法输入返回 `{"error": "..."}`。

`POST /api/buoy` 示例：

```json
{
  "density": 600,
  "volume": 2,
  "mass": 1200,
  "fluid_density": 1000
}
```

`POST /api/draft` 另需水线面积与型深（或船长、船宽与型深）：

```json
{
  "density": 600,
  "volume": 2,
  "mass": 1200,
  "fluid_density": 1000,
  "waterline_area": 2,
  "moulded_depth": 1,
  "length": 2,
  "breadth": 1
}
```

## 物理约定

- g = 9.81 m/s²，浮力不得漏掉 g。
- 棱柱外形体积 V_geom = A_wl · D。
- 中性判据：物体与流体密度相对差不超过 1e-9，或绝对差极小。
- 竖直方向只给出沉浮状态与小倾角提示；不做 GZ 曲线或大倾角复原力臂。

## 构建与测试

```bash
go build ./...
go test ./...
```

纯标准库。求解在 `internal/`：`buoy`、`draft`、`density`、`displace`、`freeboard`、`stability`、`hull`、`httpapi`。`main.go` 只接线。镜像 `EXPOSE 8080`，进程入口无参数即监听 HTTP。

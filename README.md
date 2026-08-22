# hall-vh — 霍尔电压核算命令行工具

hall-vh 是一个霍尔效应核算工具：给定薄膜样品的电流 I、磁感应强度 B、厚度 t 与载流子浓度 n（或霍尔系数 RH）及载流子类型（n 型电子 / p 型空穴），按 VH = I·B/(n·q·t)（等价于 RH·I·B/t）算出霍尔电压 VH、霍尔系数 RH 与载流子类型，并在给出宽度或电导率时进一步给出霍尔电场 EH 与迁移率 μ = |RH|·σ。它只核算长条薄膜样品的霍尔效应本身（电流沿长向、B 垂直薄膜、VH 沿宽度），不做传感器选型、不做线圈电感、不做实验预约；样品的输入数值全部来自本地 JSON 算例文件，无网络依赖。

## 用法

```text
go run . voltage example/n-gaas.json
```

打印 n-GaAs 算例（I=10 mA、B=0.5 T、t=0.5 mm、n=1e21 m⁻³、n 型）的霍尔电压 VH ≈ −62.4 mV、霍尔系数 RH ≈ −6.24×10⁻³ m³/C 与载流子类型 electron（n 型）。把文件路径换成任意 sample JSON 即可。

其他子命令：

```text
go run . voltage example/p-silicon.json   # p 型对照：VH 与 RH 为正
go run . field example/n-gaas.json        # 霍尔电场（算例含宽度 w=2 mm）
go run . mobility example/n-gaas.json     # 迁移率 μ = |RH|·σ（算例含 σ）
go run . checks example/n-gaas.json       # 交叉规则自检（I 加倍 / B 反向 / t 加倍 / 类型翻转 / 零场）
go run . help
```

算例：`example/n-gaas.json`（n 型砷化镓，主算例）、`example/p-silicon.json`（p 型硅，符号对照）。sample JSON 字段为 `name`、`material`（可选）、`current`（I，A）、`field`（B，T）、`thickness`（t，m）、`density`（n，m⁻³）与 `type`（"n" 或 "p"），或改用 `hall_coefficient`（RH，m³/C）代替 `density`；可选字段 `width`（w，m，用于霍尔电场）与 `conductivity`（σ，S/m，用于迁移率）。未知字段会被拒绝。

## 关键约定

- **符号约定（Lorentz 右手系）**：电流沿 +x，B 沿 +z 垂直薄膜，霍尔电压沿宽度方向（+y）测得。n 型（电子 q=−e）的 VH 与 RH 为负，p 型（空穴 q=+e）为正；同一 |n| 下两种类型仅符号相反、绝对值相同。
- **公式一致性**：VH = I·B/(n·q·t) 与 VH = RH·I·B/t 必须同时成立，RH = 1/(q·n)，q 的正负由类型决定，n 为浓度绝对值。
- **交叉规则**：只把 I 加倍 → VH 加倍；只把 B 反向 → VH 反向；只把 t 加倍 → VH 减半；B=0 或 I=0 → VH=0。`checks` 子命令对给定算例逐条验证。
- **量纲**：I 与 B 未给全（缺字段）→ error；厚度 t≤0、浓度 n≤0、电导率 σ≤0、宽度 w≤0 → error；`density` 与 `hall_coefficient` 同给时必须一致。
- **输入校验**：JSON 必须为单个对象，未知字段直接拒绝（如 `latt` 式的笔误不会被静默忽略）；NaN / ±Inf 视为非法。
- **迁移率薄路径**：μ = |RH|·σ，电导率由用户提供，不做电阻率反推。
- **边界**：不计算螺线管磁场（B=μ₀·n·I 的匝密度 n 与载流子浓度 n 无关，本工具只收 B 本身），不做霍尔芯片商城。

非法输入（文件不存在、JSON 损坏、缺字段、数值越界）都以明文写 stderr 并以非零码退出，不会静默返回错误数值。

## 构建与测试

```text
go build ./...
go test ./...
```

纯标准库，无第三方依赖，无 cgo，`CGO_ENABLED=0` 下构建。

## 许可

MIT，见 [LICENSE](./LICENSE)。

# hodgkin-hh

hodgkin-hh 是一个 Hodgkin–Huxley 膜电位核算工具：给定膜电容、钠/钾最大电导、漏电导与钳位电流，后端用固定步长积分出 V(t)、门控变量 m/h/n，并判定是否发出动作电位（超射）。它实现的是神经膜电生理内核，输入是膜参数与电流波形，输出是电压时间序列与尖峰判定，不做信号分类，也不做任何控制回路整定。

- 输入：JSON（膜参数 + 刺激波形），示例见 `example/squid-axon.json`（枪乌贼轴突数量级）
- 输出：V(t)、m/h/n 门控、Istim 波形、尖峰数、超射幅度、静息/终值电位
- 边界：单个膜片、全细胞电导模型；无空间离散，无突触网络，无神经编码解码
- 非法参数（膜电容 ≤ 0、电导为负、时长 ≤ 0）与积分发散均以 error 返回，绝不静默

## 用法

```text
go run . -trace example/squid-axon.json    # 积分一个算例并打印尖峰判定
go run . -threshold example/squid-axon.json  # 扫描电流幅度，输出刚好打峰的 I
go run . -http :8080                       # 启动 Web 控制台：http://localhost:8080
```

`example/squid-axon.json` 内置枪乌贼轴突参数：1 ms、10 μA/cm² 的钳位脉冲在 4 ms 窗口内打出一个带超射的动作电位。

## 关键约定

- **积分**：固定步长，默认经典四阶 Runge-Kutta（`"method": "rk4"`），可选显式前向 Euler（`"method": "euler"`）；`dt_ms` 全程不变。
- **尖峰判定**：V 从低于 `spikeThresholdMv`（默认 0 mV）上升穿越阈值计 1 个尖峰，穿越时刻按相邻采样线性插值；判定完全由数值过零完成，不依赖肉眼观察。
- **静息**：`resting_mV` 是膜在当前门控下的电流平衡电位（二分求解），撤刺激后 V 应回到该电位附近。
- **不收敛**：|V| 越过硬边界或状态变量变为非有限值时积分以 error 终止，并提示减小步长。

## 模型

```text
Cm * dV/dt = -INa - IK - IL + Istim

INa = gNa * m^3 * h * (V - ENa)
IK  = gK  * n^4 * (V - EK)
IL  = gL  * (V - EL)
```

门控 m/h/n 使用 Hodgkin–Huxley 1952 标准系数 α(V)、β(V)，并带 Q10 温度校正（基准 6.3 °C）。单位约定：电压 mV、电导 mS/cm²、电流 μA/cm²、电容 μF/cm²、时间 ms。

## HTTP API

- `POST /api/trace`：请求体为膜参数 + 刺激，返回 V(t)、门控、Istim 与尖峰判定
- `POST /api/threshold`：在 `scan` 内扫电流幅度，返回刚好达到目标尖峰数的最小 I
- `GET /api/example`：返回内置示例算例
- `/`：Web 控制台，膜电位折线直接绘制 `/api/trace` 返回的数值

所有接口均返回 JSON；失败时 `ok` 为 false 且 `error` 字段给出原因。

## 构建 / 测试

```text
go build ./...     # 编译（纯标准库）
go test ./...      # 单元测试（kinetics / membrane / integrate / webapi 四包）
```

## 目录

```text
internal/kinetics  门控速率、稳态与温度校正
internal/membrane  膜参数、校验、离子电流与刺激模型
internal/integrate 固定步长求解、过零判定、电流扫描
internal/webapi    JSON 接口与 HTTP 处理器
web/               由同一进程提供的静态前端
example/           示例算例
```

# adortb-incrementality

十一期服务。增量测试（Incrementality Testing）平台，支持 Holdout、Geo 和 Ghost 三种实验设计，科学衡量广告的真实增量效果（Uplift）。

## 算法概述

### 三种实验方法

| 方法 | 粒度 | 说明 |
|------|------|------|
| **Holdout** | 用户级 | 随机抽取 X% 用户不投广告（control），对比自然转化率 |
| **Geo** | 地理区域级 | 将不同地区分配到 treatment/control，消除用户泄漏 |
| **Ghost** | 竞价级 | treatment 正常投放，control 参与竞价但不展示，精确对照 |

### 用户分配（Splitter）

确定性哈希分配，保证幂等性（同用户多次调用结果一致）：

```
hash = xxhash(expID + "|" + unitID)
bucket = hash % 100
group = (bucket < treatmentPct) ? TREATMENT : CONTROL
```

数据库使用 `INSERT ... ON CONFLICT DO NOTHING` 防止并发重复插入。

### Uplift（增量效果）计算

**绝对 Uplift：**
```
AbsoluteLift = TreatmentRate - ControlRate

TreatmentRate = treatmentConv / treatmentN
ControlRate   = controlConv / controlN
```

**相对 Uplift：**
```
RelativeLift = AbsoluteLift / ControlRate
```

**增量转化量：**
```
IncrementalConversions = AbsoluteLift × treatmentN
```

**单次增量成本（CPI）：**
```
CPIncremental = treatmentSpend / IncrementalConversions
```

### 置信区间（Delta Method）

使用 **Delta Method** 近似相对 uplift 的 95% 置信区间：

```
Var(relative_lift) ≈ (1/cRate²)·Var(tRate) + (tRate/cRate²)²·Var(cRate)

其中：
  Var(tRate) = tRate·(1-tRate) / tN    （二项分布方差）
  Var(cRate) = cRate·(1-cRate) / cN

CI_95 = relative_lift ± 1.96 · √Var(relative_lift)
```

### 统计显著性检验

使用 **Z检验**（双尾）判断 uplift 是否显著：

```
Z = AbsoluteLift / SE_pooled
p-value = 2 × (1 - Φ(|Z|))    Φ为标准正态CDF
显著水平：p < 0.05
```

### 功效分析（Power Analysis）

实验前估算所需样本量，确保检测到目标 Uplift：

```
n = (Z_{1-α/2} + Z_{1-β})² · (p₁(1-p₁) + p₂(1-p₂)) / (p₁-p₂)²

α = 0.05（显著水平），β = 0.2（功效=80%）
Z_{0.975} = 1.96，Z_{0.8} = 0.84
```

## 快速开始

```bash
go build -o bin/incrementality ./cmd/incrementality
./bin/incrementality -port 8084

# 创建 Holdout 实验
curl -X POST http://localhost:8084/v1/experiments \
  -d '{"method":"holdout","treatment_pct":20,"name":"Q2 Brand Campaign"}'

# 查询用户分组
curl -X GET http://localhost:8084/v1/experiments/123/assign?unit_id=user_abc
```

## API 端点

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/v1/experiments` | 创建实验 |
| GET  | `/v1/experiments/:id/assign` | 获取/分配用户分组 |
| POST | `/v1/experiments/:id/results` | 提交实验结果 |
| GET  | `/v1/experiments/:id/lift` | 计算 Uplift 报告 |
| GET  | `/metrics` | Prometheus 指标 |

## 输出示例

```json
{
  "experiment_id": 123,
  "method": "holdout",
  "lift": {
    "treatment_rate": 0.0423,
    "control_rate": 0.0318,
    "absolute_lift": 0.0105,
    "relative_lift": 0.330,
    "incremental_conversions": 2100.0,
    "ci_lower": 0.18,
    "ci_upper": 0.48,
    "cp_incremental": 4.76
  },
  "significance": {
    "p_value": 0.003,
    "significant": true
  }
}
```

## 模型评估指标

| 指标 | 说明 |
|------|------|
| Relative Uplift | 相对增量提升率 |
| CPI（Cost Per Incremental） | 每次增量转化成本 |
| p-value | 统计显著性（< 0.05 为显著）|
| 置信区间（95% CI） | Delta Method 近似 |

## 技术栈

- **语言**: Go
- **数据库**: PostgreSQL（实验配置 + 分组分配）
- **统计**: 纯 Go 实现（Z检验、Delta Method、功效分析）

## 目录结构

```
adortb-incrementality/
├── cmd/incrementality/
├── internal/
│   ├── api/
│   ├── analysis/           # 结果聚合 + 报告
│   ├── client/             # Go SDK
│   ├── experiment/
│   │   ├── holdout.go      # Holdout 实验管理
│   │   ├── geo.go          # Geo 实验管理
│   │   ├── ghost.go        # Ghost 实验管理
│   │   ├── splitter.go     # 确定性哈希分配
│   │   └── model.go        # 数据模型
│   └── statistics/
│       ├── lift_calculator.go   # Uplift 计算 + Delta Method CI
│       ├── significance.go      # Z 检验
│       └── power.go             # 功效分析（样本量估算）
└── migrations/
```

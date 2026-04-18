# Architecture — adortb-incrementality

## 系统概览

```
┌──────────────────────────────────────────────────────┐
│                   HTTP API Server                     │
│  /v1/experiments  /v1/assign  /v1/lift                │
└───────────────────────────┬──────────────────────────┘
                            │
           ┌────────────────▼────────────────┐
           │         Experiment Manager        │
           │   HoldoutManager                 │
           │   GeoManager                     │
           │   GhostManager                   │
           └────────────────┬────────────────┘
                            │
           ┌────────────────▼────────────────┐
           │            Splitter              │
           │  unitID → Group (hash-based)     │
           └────────────────┬────────────────┘
                            │
           ┌────────────────▼────────────────┐
           │         PostgreSQL DB            │
           │  incrementality_assignments      │
           └────────────────┬────────────────┘
                            │ 实验结束后
           ┌────────────────▼────────────────┐
           │       Statistics Module          │
           │  LiftCalculator + Significance   │
           │  + PowerAnalysis                 │
           └─────────────────────────────────┘
```

## 实验生命周期

```
1. 实验创建
   POST /v1/experiments
   → 配置 method=holdout/geo/ghost
   → 设置 treatmentPct、targeting

2. 用户分配（实验运行期间）
   GET /v1/experiments/:id/assign?unit_id=xxx
   → Splitter.Assign(expID, unitID, treatmentPct)
   → DB INSERT ... ON CONFLICT DO NOTHING
   → 返回 {group: "treatment" | "control"}

3. 投放控制
   treatment → 正常投广告
   control   → 不投广告（holdout）/ 不展示（ghost）

4. 结果收集
   POST /v1/experiments/:id/results
   → 上报 treatmentN, treatmentConv, controlN, controlConv, spend

5. Uplift 分析
   GET /v1/experiments/:id/lift
   → Calculator.Compute() → LiftResult
   → Significance check → p-value
   → 生成完整报告
```

## 用户分配时序图

```
Ad Server / Client     API Handler     Splitter        PostgreSQL
      │                    │               │                │
      │─ GET /assign ──────►│               │                │
      │                    │─ findAssignment ────────────────►
      │                    │◄── nil (未分配) ────────────────│
      │                    │─ Assign(expID, unitID, pct) ──►│
      │                    │◄── group ──────────────────────│
      │                    │─ INSERT assignment ────────────►
      │                    │◄── id ─────────────────────────│
      │◄── {group: "treatment"} ─│               │          │
```

## 统计计算流程

```
输入：treatmentN=10000, treatmentConv=423
      controlN=10000,   controlConv=318
      treatmentSpend=10000.0
    │
    ▼
┌──────────────────────────────────────────────────────┐
│                Calculator.Compute()                   │
│                                                       │
│  tRate = 423 / 10000 = 0.0423                        │
│  cRate = 318 / 10000 = 0.0318                        │
│                                                       │
│  absLift    = 0.0423 - 0.0318 = 0.0105               │
│  relLift    = 0.0105 / 0.0318 = 0.330                │
│  incrConv   = 0.0105 × 10000 = 105.0                 │
│  cpIncr     = 10000 / 105.0  = 95.2                  │
│                                                       │
│  Delta Method CI:                                     │
│    varT = 0.0423×(1-0.0423)/10000 = 4.05e-6          │
│    varC = 0.0318×(1-0.0318)/10000 = 3.07e-6          │
│    varLift = (1/0.0318²)×4.05e-6 + (0.0423/0.0318²)²×3.07e-6
│    se = √varLift                                      │
│    CI_95 = [0.330-1.96·se, 0.330+1.96·se]            │
└──────────────────────────────────────────────────────┘
    │
    ▼
LiftResult { RelativeLift: 0.330, LiftCILower: 0.18, LiftCIUpper: 0.48 }
```

## 三种实验方法对比

```
┌───────────┬──────────────┬───────────────┬─────────────────────┐
│ 方法       │ 分配粒度     │ 优点           │ 缺点                │
├───────────┼──────────────┼───────────────┼─────────────────────┤
│ Holdout   │ 用户         │ 精确、个体级   │ 用户泄漏风险        │
│ Geo       │ 地理区域     │ 无用户泄漏     │ 区域效应混淆        │
│ Ghost     │ 竞价请求     │ 完美反事实     │ 依赖竞价系统支持    │
└───────────┴──────────────┴───────────────┴─────────────────────┘
```

## 数据输入输出

### 输入

| 字段 | 类型 | 来源 |
|------|------|------|
| unit_id | string | 用户ID/地理编码 |
| experiment_id | int64 | 实验配置 DB |
| treatmentConv/controlConv | int64 | 转化追踪系统 |
| treatmentSpend | float64 | 花费数据仓库 |

### 输出（Uplift 报告）

```json
{
  "absolute_lift": 0.0105,
  "relative_lift": 0.330,
  "incremental_conversions": 105.0,
  "lift_ci_lower": 0.18,
  "lift_ci_upper": 0.48,
  "cp_incremental": 95.2,
  "p_value": 0.003,
  "significant": true
}
```

## 评估指标

| 指标 | 含义 | 健康值 |
|------|------|-------|
| Relative Uplift | 相对增量转化率 | > 0%（正向增量）|
| CPI | 每增量转化成本 | 低于目标 CPA |
| p-value | 统计显著性 | < 0.05 |
| 95% CI | 不确定性范围 | 不跨越 0 |
| 功效（Power） | 实验设计阶段 | ≥ 80% |

## 依赖关系

```
adortb-incrementality
└── PostgreSQL  （实验配置 + 分组分配持久化）
```

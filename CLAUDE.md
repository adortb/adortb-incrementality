# CLAUDE.md — adortb-incrementality

## 项目角色

十一期服务：增量测试平台。统计计算的正确性是核心，错误的 p-value 或 CI 会导致错误的营销决策。

## 关键函数与复杂度

| 函数 | 文件 | 复杂度 | 说明 |
|------|------|--------|------|
| `Splitter.Assign` | `experiment/splitter.go` | O(1) | 确定性哈希分配，无状态 |
| `HoldoutManager.GetOrAssign` | `experiment/holdout.go` | O(1) DB查询 | 幂等分配，DB层面 UPSERT |
| `GeoManager.GetOrAssignByGeo` | `experiment/geo.go` | O(G) | G=targeting geos数量 |
| `Calculator.Compute` | `statistics/lift_calculator.go` | O(1) | Uplift + Delta Method CI |
| `deltaMethodCI` | `statistics/lift_calculator.go` | O(1) | 方差传播近似 |

## 统计计算规范

**Delta Method CI 公式（不得修改）：**
```
varLift = (1/cRate²)·varT + (tRate/cRate²)²·varC
se = √varLift
CI = relLift ± 1.96·se     (双尾 95%)
```

注意事项：
- `cRate == 0` 时直接返回 `(0, 0)`，防止除零
- `treatmentN <= 0` 或 `controlN <= 0` 时返回 error，不做降级处理
- `IncrementalConv` 可能为负数（广告有害），不应裁剪为 0

**Z 检验（significance.go）：**
- 使用标准正态分布，双尾检验
- 显著水平 α = 0.05
- **不要**使用 t 检验（样本量通常足够大，Z 近似成立）

## 实验分配幂等性

- `GetOrAssign`、`GetOrAssignByGeo` 必须**幂等**
- 使用 `INSERT ... ON CONFLICT DO NOTHING` 防止并发重复插入
- 并发冲突（INSERT 返回 0 行）时立即 retry `findAssignment`
- 不要在应用层加全局锁，DB 主键约束已保证正确性

## 功效分析规范

`power.go` 的 `SampleSize` 函数：
```
n ≥ (Z_{α/2} + Z_β)² · (p1(1-p1) + p2(1-p2)) / (p1-p2)²
```
- 向上取整（`math.Ceil`）
- 默认 α=0.05（Z=1.96），β=0.2（Z=0.84，即80%功效）

## Geo 实验注意事项

- Geo 字符串区分大小写，统一使用大写国家代码（如 "US"、"CN"）
- `isGeoAllowed` 用 Targeting JSON 的 `Geos` 字段过滤，空列表表示全量
- 地理分配 unitID = geo 字符串（不是用户ID）

## Ghost 实验注意事项

- Ghost 实验逻辑在竞价系统中嵌入，此服务仅做分配和结果收集
- Control 组用户参与竞价但不展示广告，需竞价系统配合记录 counterfactual

## 测试

```bash
go test -race ./...
go test -v ./internal/statistics/ -run TestLift
go test -v ./internal/statistics/ -run TestSignificance
go test -v ./internal/statistics/ -run TestPower
go test -v ./internal/experiment/ -run TestSplitter
```

关键测试：
- `statistics/lift_calculator_test.go` — Uplift 数值正确性、边界（cRate=0）
- `statistics/power_test.go` — 样本量公式正确性
- `statistics/significance_test.go` — Z 检验 p-value
- `experiment/splitter_test.go` — 分配确定性、分组比例统计

## 数据库 Schema

```sql
-- migrations/001_incrementality.up.sql
CREATE TABLE incrementality_assignments (
    id             BIGSERIAL PRIMARY KEY,
    experiment_id  BIGINT NOT NULL,
    unit_id        TEXT NOT NULL,
    group_name     TEXT NOT NULL,
    assigned_at    TIMESTAMPTZ NOT NULL,
    UNIQUE (experiment_id, unit_id)
);
```

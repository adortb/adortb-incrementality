package analysis

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/adortb/adortb-incrementality/internal/experiment"
	"github.com/adortb/adortb-incrementality/internal/statistics"
)

// Report 完整的 lift 报表。
type Report struct {
	ExperimentID int64                   `json:"experiment_id"`
	MetricName   string                  `json:"metric_name"`
	Data         *GroupConvData          `json:"data"`
	Lift         *statistics.LiftResult  `json:"lift"`
	ZTest        *statistics.ZTestResult `json:"z_test"`
	ComputedAt   time.Time               `json:"computed_at"`
}

// Reporter 生成 lift 报表并持久化结果。
type Reporter struct {
	db         *sql.DB
	aggregator *Aggregator
	calculator *statistics.Calculator
	tester     *statistics.Tester
}

func NewReporter(db *sql.DB, aggregator *Aggregator) *Reporter {
	return &Reporter{
		db:         db,
		aggregator: aggregator,
		calculator: statistics.NewCalculator(),
		tester:     statistics.NewTester(),
	}
}

// GenerateReport 从 ClickHouse 聚合数据，计算 lift 和显著性，返回报表。
func (r *Reporter) GenerateReport(ctx context.Context, experimentID int64, metricName string) (*Report, error) {
	data, err := r.aggregator.AggregateConversions(ctx, experimentID, metricName)
	if err != nil {
		return nil, fmt.Errorf("aggregate: %w", err)
	}

	lift, err := r.calculator.Compute(data.TreatmentN, data.TreatmentConv, data.ControlN, data.ControlConv, 0)
	if err != nil {
		return nil, fmt.Errorf("compute lift: %w", err)
	}

	ztest, err := r.tester.TwoProportionZTest(data.TreatmentN, data.TreatmentConv, data.ControlN, data.ControlConv)
	if err != nil {
		return nil, fmt.Errorf("z-test: %w", err)
	}

	return &Report{
		ExperimentID: experimentID,
		MetricName:   metricName,
		Data:         data,
		Lift:         lift,
		ZTest:        ztest,
		ComputedAt:   time.Now().UTC(),
	}, nil
}

// Snapshot 将报表结果持久化到 PostgreSQL。
func (r *Reporter) Snapshot(ctx context.Context, rep *Report) (*experiment.Result, error) {
	now := time.Now().UTC()
	var id int64
	err := r.db.QueryRowContext(ctx,
		`INSERT INTO incrementality_results
		 (experiment_id, metric_name, treatment_n, treatment_conv, control_n, control_conv,
		  lift, lift_ci_lower, lift_ci_upper, p_value, is_significant, computed_at)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)
		 RETURNING id`,
		rep.ExperimentID, rep.MetricName,
		rep.Data.TreatmentN, rep.Data.TreatmentConv,
		rep.Data.ControlN, rep.Data.ControlConv,
		rep.Lift.RelativeLift, rep.Lift.LiftCILower, rep.Lift.LiftCIUpper,
		rep.ZTest.PValue, rep.ZTest.IsSignificant, now,
	).Scan(&id)
	if err != nil {
		return nil, fmt.Errorf("snapshot: %w", err)
	}

	return &experiment.Result{
		ID:            id,
		ExperimentID:  rep.ExperimentID,
		MetricName:    rep.MetricName,
		TreatmentN:    rep.Data.TreatmentN,
		TreatmentConv: rep.Data.TreatmentConv,
		ControlN:      rep.Data.ControlN,
		ControlConv:   rep.Data.ControlConv,
		Lift:          rep.Lift.RelativeLift,
		LiftCILower:   rep.Lift.LiftCILower,
		LiftCIUpper:   rep.Lift.LiftCIUpper,
		PValue:        rep.ZTest.PValue,
		IsSignificant: rep.ZTest.IsSignificant,
		ComputedAt:    now,
	}, nil
}

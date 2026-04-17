package analysis

import (
	"context"
	"fmt"

	"github.com/ClickHouse/clickhouse-go/v2"
)

// GroupConvData 某实验某指标的分组转化数据。
type GroupConvData struct {
	ExperimentID int64
	MetricName   string
	TreatmentN   int64
	TreatmentConv int64
	ControlN     int64
	ControlConv  int64
}

// Aggregator 从 ClickHouse 聚合实验各组的曝光和转化数据。
type Aggregator struct {
	ch clickhouse.Conn
}

func NewAggregator(ch clickhouse.Conn) *Aggregator {
	return &Aggregator{ch: ch}
}

// AggregateConversions 按实验 ID 和指标从 ClickHouse 聚合各组的转化数据。
// 假设 ClickHouse 中存在 incrementality_events 表：
//   experiment_id UInt64, unit_id String, group_name String,
//   metric_name String, event_type String, ts DateTime
func (a *Aggregator) AggregateConversions(ctx context.Context, experimentID int64, metricName string) (*GroupConvData, error) {
	query := `
		SELECT
			group_name,
			countDistinct(unit_id) AS n,
			countDistinctIf(unit_id, event_type = 'conversion') AS conv
		FROM incrementality_events
		WHERE experiment_id = ? AND metric_name = ?
		GROUP BY group_name
	`

	rows, err := a.ch.Query(ctx, query, experimentID, metricName)
	if err != nil {
		return nil, fmt.Errorf("ch query: %w", err)
	}
	defer rows.Close()

	result := &GroupConvData{
		ExperimentID: experimentID,
		MetricName:   metricName,
	}

	for rows.Next() {
		var groupName string
		var n, conv int64
		if err := rows.Scan(&groupName, &n, &conv); err != nil {
			return nil, fmt.Errorf("scan row: %w", err)
		}
		switch groupName {
		case "treatment":
			result.TreatmentN = n
			result.TreatmentConv = conv
		case "control":
			result.ControlN = n
			result.ControlConv = conv
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration: %w", err)
	}
	return result, nil
}

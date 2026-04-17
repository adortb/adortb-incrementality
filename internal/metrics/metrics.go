package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var (
	AssignTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Namespace: "incrementality",
		Name:      "assign_total",
		Help:      "实验分组总次数",
	}, []string{"experiment_id", "method", "group"})

	EventTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Namespace: "incrementality",
		Name:      "event_total",
		Help:      "事件记录总次数",
	}, []string{"experiment_id", "event_type"})

	GhostBidTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Namespace: "incrementality",
		Name:      "ghost_bid_total",
		Help:      "Ghost bid 记录次数",
	}, []string{"experiment_id", "would_have_won"})

	SnapshotTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Namespace: "incrementality",
		Name:      "snapshot_total",
		Help:      "结果快照次数",
	}, []string{"experiment_id", "metric"})

	HTTPDuration = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Namespace: "incrementality",
		Name:      "http_request_duration_seconds",
		Help:      "HTTP 请求耗时",
		Buckets:   prometheus.DefBuckets,
	}, []string{"method", "path", "status"})
)

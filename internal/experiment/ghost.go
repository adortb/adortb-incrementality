package experiment

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

// GhostManager 管理 Ghost Ad 实验：
//   - treatment 组：正常投广告
//   - control 组：在 ADX 竞价时记录 "would-have-won" bid，但不真正投放，不扣费
//
// 这是最科学的方法：两组用户都具备"会被投广告"的特征，消除选择偏差。
type GhostManager struct {
	db       *sql.DB
	splitter *Splitter
}

func NewGhostManager(db *sql.DB, splitter *Splitter) *GhostManager {
	return &GhostManager{db: db, splitter: splitter}
}

// GetOrAssign 返回 ghost 实验中用户的分组。
func (m *GhostManager) GetOrAssign(ctx context.Context, exp *Experiment, unitID string) (*Assignment, error) {
	if exp.Method != MethodGhost {
		return nil, fmt.Errorf("experiment %d is not a ghost experiment", exp.ID)
	}

	existing, err := m.findAssignment(ctx, exp.ID, unitID)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return existing, nil
	}

	grp := m.splitter.Assign(exp.ID, unitID, exp.TreatmentPct)
	return m.persistAssignment(ctx, exp.ID, unitID, grp)
}

// RecordGhostBid 记录 control 组的虚拟竞胜事件（not billed, not shown）。
func (m *GhostManager) RecordGhostBid(ctx context.Context, expID int64, unitID string, campaignID *int64, wouldHaveWon bool, bidPrice float64) error {
	_, err := m.db.ExecContext(ctx,
		`INSERT INTO incrementality_ghost_bids
		 (experiment_id, unit_id, campaign_id, would_have_won, bid_price, recorded_at)
		 VALUES ($1, $2, $3, $4, $5, $6)`,
		expID, unitID, campaignID, wouldHaveWon, bidPrice, time.Now().UTC(),
	)
	if err != nil {
		return fmt.Errorf("record ghost bid: %w", err)
	}
	return nil
}

// GhostBidStats 返回某实验中 control 组的 ghost bid 统计。
type GhostBidStats struct {
	TotalBids    int64
	WouldHaveWon int64
}

func (m *GhostManager) GetGhostBidStats(ctx context.Context, expID int64) (*GhostBidStats, error) {
	row := m.db.QueryRowContext(ctx,
		`SELECT COUNT(*), SUM(CASE WHEN would_have_won THEN 1 ELSE 0 END)
		 FROM incrementality_ghost_bids
		 WHERE experiment_id = $1`,
		expID,
	)
	s := &GhostBidStats{}
	if err := row.Scan(&s.TotalBids, &s.WouldHaveWon); err != nil {
		return nil, fmt.Errorf("get ghost bid stats: %w", err)
	}
	return s, nil
}

func (m *GhostManager) findAssignment(ctx context.Context, expID int64, unitID string) (*Assignment, error) {
	row := m.db.QueryRowContext(ctx,
		`SELECT id, experiment_id, unit_id, group_name, assigned_at
		 FROM incrementality_assignments
		 WHERE experiment_id = $1 AND unit_id = $2 LIMIT 1`,
		expID, unitID,
	)
	a := &Assignment{}
	err := row.Scan(&a.ID, &a.ExperimentID, &a.UnitID, &a.GroupName, &a.AssignedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("find ghost assignment: %w", err)
	}
	return a, nil
}

func (m *GhostManager) persistAssignment(ctx context.Context, expID int64, unitID string, grp Group) (*Assignment, error) {
	now := time.Now().UTC()
	var id int64
	err := m.db.QueryRowContext(ctx,
		`INSERT INTO incrementality_assignments (experiment_id, unit_id, group_name, assigned_at)
		 VALUES ($1, $2, $3, $4)
		 ON CONFLICT DO NOTHING
		 RETURNING id`,
		expID, unitID, string(grp), now,
	).Scan(&id)
	if err == sql.ErrNoRows {
		return m.findAssignment(ctx, expID, unitID)
	}
	if err != nil {
		return nil, fmt.Errorf("persist ghost assignment: %w", err)
	}
	return &Assignment{
		ID:           id,
		ExperimentID: expID,
		UnitID:       unitID,
		GroupName:    grp,
		AssignedAt:   now,
	}, nil
}

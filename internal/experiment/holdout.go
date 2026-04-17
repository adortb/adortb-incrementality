package experiment

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

// HoldoutManager 管理 Holdout 实验：随机抽出一部分用户不投广告（control），观察自然转化率。
type HoldoutManager struct {
	db       *sql.DB
	splitter *Splitter
}

func NewHoldoutManager(db *sql.DB, splitter *Splitter) *HoldoutManager {
	return &HoldoutManager{db: db, splitter: splitter}
}

// GetOrAssign 返回用户在该 holdout 实验中的分组（幂等：同用户多次调用结果一致）。
func (m *HoldoutManager) GetOrAssign(ctx context.Context, exp *Experiment, unitID string) (*Assignment, error) {
	if exp.Method != MethodHoldout {
		return nil, fmt.Errorf("experiment %d is not a holdout experiment", exp.ID)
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

// ShouldShowAd holdout 实验中 treatment 组看广告，control 组不看。
func (m *HoldoutManager) ShouldShowAd(grp Group) bool {
	return grp == GroupTreatment
}

func (m *HoldoutManager) findAssignment(ctx context.Context, expID int64, unitID string) (*Assignment, error) {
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
		return nil, fmt.Errorf("find assignment: %w", err)
	}
	return a, nil
}

func (m *HoldoutManager) persistAssignment(ctx context.Context, expID int64, unitID string, grp Group) (*Assignment, error) {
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
		// 并发冲突，重新读取
		return m.findAssignment(ctx, expID, unitID)
	}
	if err != nil {
		return nil, fmt.Errorf("persist assignment: %w", err)
	}
	return &Assignment{
		ID:           id,
		ExperimentID: expID,
		UnitID:       unitID,
		GroupName:    grp,
		AssignedAt:   now,
	}, nil
}

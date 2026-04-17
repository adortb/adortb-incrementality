package experiment

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"
)

// GeoManager 管理 Geo 实验：将不同地区分配到 treatment/control，
// 一个地区投广告，另一个地区不投，对比转化率差异。
type GeoManager struct {
	db       *sql.DB
	splitter *Splitter
}

func NewGeoManager(db *sql.DB, splitter *Splitter) *GeoManager {
	return &GeoManager{db: db, splitter: splitter}
}

// GetOrAssignByGeo 按地理区域分配实验组。
// 以 geo 字符串作为 unitID，保证同一 geo 始终落入同一组。
func (m *GeoManager) GetOrAssignByGeo(ctx context.Context, exp *Experiment, geo string) (*Assignment, error) {
	if exp.Method != MethodGeo {
		return nil, fmt.Errorf("experiment %d is not a geo experiment", exp.ID)
	}
	if geo == "" {
		return nil, fmt.Errorf("geo must not be empty for geo experiment")
	}

	if allowed, err := m.isGeoAllowed(exp, geo); err != nil {
		return nil, err
	} else if !allowed {
		return nil, fmt.Errorf("geo %q not in experiment targeting", geo)
	}

	existing, err := m.findAssignment(ctx, exp.ID, geo)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return existing, nil
	}

	grp := m.splitter.Assign(exp.ID, geo, exp.TreatmentPct)
	return m.persistAssignment(ctx, exp.ID, geo, grp)
}

func (m *GeoManager) isGeoAllowed(exp *Experiment, geo string) (bool, error) {
	if len(exp.Targeting) == 0 {
		return true, nil
	}
	var t Targeting
	if err := json.Unmarshal(exp.Targeting, &t); err != nil {
		return false, fmt.Errorf("unmarshal targeting: %w", err)
	}
	if len(t.Geos) == 0 {
		return true, nil
	}
	for _, g := range t.Geos {
		if g == geo {
			return true, nil
		}
	}
	return false, nil
}

func (m *GeoManager) findAssignment(ctx context.Context, expID int64, unitID string) (*Assignment, error) {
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
		return nil, fmt.Errorf("find geo assignment: %w", err)
	}
	return a, nil
}

func (m *GeoManager) persistAssignment(ctx context.Context, expID int64, unitID string, grp Group) (*Assignment, error) {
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
		return nil, fmt.Errorf("persist geo assignment: %w", err)
	}
	return &Assignment{
		ID:           id,
		ExperimentID: expID,
		UnitID:       unitID,
		GroupName:    grp,
		AssignedAt:   now,
	}, nil
}

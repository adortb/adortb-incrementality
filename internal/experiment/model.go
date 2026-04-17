package experiment

import (
	"encoding/json"
	"time"
)

type Method string

const (
	MethodHoldout Method = "holdout"
	MethodGeo     Method = "geo"
	MethodGhost   Method = "ghost"
)

type Status string

const (
	StatusDraft   Status = "draft"
	StatusRunning Status = "running"
	StatusStopped Status = "stopped"
	StatusArchived Status = "archived"
)

type Group string

const (
	GroupTreatment Group = "treatment"
	GroupControl   Group = "control"
)

type Targeting struct {
	Geos    []string `json:"geos,omitempty"`
	Devices []string `json:"devices,omitempty"`
}

type Experiment struct {
	ID             int64           `json:"id" db:"id"`
	Name           string          `json:"name" db:"name"`
	Method         Method          `json:"method" db:"method"`
	CampaignID     *int64          `json:"campaign_id,omitempty" db:"campaign_id"`
	TreatmentPct   int             `json:"treatment_pct" db:"treatment_pct"`
	Targeting      json.RawMessage `json:"targeting,omitempty" db:"targeting"`
	PrimaryMetric  string          `json:"primary_metric" db:"primary_metric"`
	StartAt        *time.Time      `json:"start_at,omitempty" db:"start_at"`
	EndAt          *time.Time      `json:"end_at,omitempty" db:"end_at"`
	Status         Status          `json:"status" db:"status"`
	CreatedAt      time.Time       `json:"created_at" db:"created_at"`
}

type Assignment struct {
	ID           int64     `json:"id" db:"id"`
	ExperimentID int64     `json:"experiment_id" db:"experiment_id"`
	UnitID       string    `json:"unit_id" db:"unit_id"`
	GroupName    Group     `json:"group_name" db:"group_name"`
	AssignedAt   time.Time `json:"assigned_at" db:"assigned_at"`
}

type Result struct {
	ID            int64     `json:"id" db:"id"`
	ExperimentID  int64     `json:"experiment_id" db:"experiment_id"`
	MetricName    string    `json:"metric_name" db:"metric_name"`
	TreatmentN    int64     `json:"treatment_n" db:"treatment_n"`
	TreatmentConv int64     `json:"treatment_conv" db:"treatment_conv"`
	ControlN      int64     `json:"control_n" db:"control_n"`
	ControlConv   int64     `json:"control_conv" db:"control_conv"`
	Lift          float64   `json:"lift" db:"lift"`
	LiftCILower   float64   `json:"lift_ci_lower" db:"lift_ci_lower"`
	LiftCIUpper   float64   `json:"lift_ci_upper" db:"lift_ci_upper"`
	PValue        float64   `json:"p_value" db:"p_value"`
	IsSignificant bool      `json:"is_significant" db:"is_significant"`
	ComputedAt    time.Time `json:"computed_at" db:"computed_at"`
}

type GhostBid struct {
	ID           int64     `json:"id" db:"id"`
	ExperimentID int64     `json:"experiment_id" db:"experiment_id"`
	UnitID       string    `json:"unit_id" db:"unit_id"`
	CampaignID   *int64    `json:"campaign_id,omitempty" db:"campaign_id"`
	WouldHaveWon bool      `json:"would_have_won" db:"would_have_won"`
	BidPrice     float64   `json:"bid_price" db:"bid_price"`
	RecordedAt   time.Time `json:"recorded_at" db:"recorded_at"`
}

type AssignRequest struct {
	UserID     string `json:"user_id"`
	Geo        string `json:"geo,omitempty"`
	CampaignID int64  `json:"campaign_id,omitempty"`
}

type AssignResponse struct {
	ExperimentID  int64  `json:"experiment_id"`
	Group         Group  `json:"group"`
	ShouldShowAd  bool   `json:"should_show_ad"`
	RecordGhost   bool   `json:"record_ghost"`
}

type EventRequest struct {
	UnitID     string  `json:"unit_id"`
	EventType  string  `json:"event_type"` // conversion/impression
	MetricName string  `json:"metric_name"`
	Value      float64 `json:"value,omitempty"`
}

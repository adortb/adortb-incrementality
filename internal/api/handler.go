package api

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/adortb/adortb-incrementality/internal/analysis"
	"github.com/adortb/adortb-incrementality/internal/experiment"
	"github.com/adortb/adortb-incrementality/internal/metrics"
	"github.com/adortb/adortb-incrementality/internal/statistics"
)

type Handler struct {
	db       *sql.DB
	splitter *experiment.Splitter
	holdout  *experiment.HoldoutManager
	geo      *experiment.GeoManager
	ghost    *experiment.GhostManager
	reporter *analysis.Reporter
	power    *statistics.PowerAnalyzer
}

func NewHandler(db *sql.DB, reporter *analysis.Reporter) *Handler {
	splitter := experiment.NewSplitter()
	return &Handler{
		db:       db,
		splitter: splitter,
		holdout:  experiment.NewHoldoutManager(db, splitter),
		geo:      experiment.NewGeoManager(db, splitter),
		ghost:    experiment.NewGhostManager(db, splitter),
		reporter: reporter,
		power:    statistics.NewPowerAnalyzer(),
	}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/v1/experiments", h.handleExperiments)
	mux.HandleFunc("/v1/experiments/", h.handleExperimentByID)
	mux.HandleFunc("/health", h.handleHealth)
}

func (h *Handler) handleExperiments(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		h.createExperiment(w, r)
	case http.MethodGet:
		h.listExperiments(w, r)
	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func (h *Handler) handleExperimentByID(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/v1/experiments/")
	parts := strings.SplitN(path, "/", 2)

	id, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid experiment id")
		return
	}

	if len(parts) == 1 && r.Method == http.MethodGet {
		h.getExperiment(w, r, id)
		return
	}

	if len(parts) < 2 {
		writeError(w, http.StatusNotFound, "not found")
		return
	}

	action := parts[1]
	switch {
	case action == "status" && r.Method == http.MethodPut:
		h.updateStatus(w, r, id)
	case action == "assign" && r.Method == http.MethodPost:
		h.assignUnit(w, r, id)
	case action == "event" && r.Method == http.MethodPost:
		h.recordEvent(w, r, id)
	case strings.HasPrefix(action, "results") && r.Method == http.MethodGet:
		h.getResults(w, r, id)
	case action == "snapshot" && r.Method == http.MethodPost:
		h.snapshotResults(w, r, id)
	default:
		writeError(w, http.StatusNotFound, "not found")
	}
}

func (h *Handler) createExperiment(w http.ResponseWriter, r *http.Request) {
	var exp experiment.Experiment
	if err := json.NewDecoder(r.Body).Decode(&exp); err != nil {
		writeError(w, http.StatusBadRequest, "invalid body")
		return
	}
	if exp.Name == "" || exp.Method == "" || exp.TreatmentPct <= 0 || exp.TreatmentPct >= 100 {
		writeError(w, http.StatusBadRequest, "name, method, treatment_pct(1-99) are required")
		return
	}

	now := time.Now().UTC()
	var id int64
	err := h.db.QueryRowContext(r.Context(),
		`INSERT INTO incrementality_experiments
		 (name, method, campaign_id, treatment_pct, targeting, primary_metric, start_at, end_at, status, created_at)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,'draft',$9)
		 RETURNING id`,
		exp.Name, string(exp.Method), exp.CampaignID, exp.TreatmentPct,
		nullableJSON(exp.Targeting), exp.PrimaryMetric,
		exp.StartAt, exp.EndAt, now,
	).Scan(&id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, fmt.Sprintf("create experiment: %v", err))
		return
	}
	exp.ID = id
	exp.Status = experiment.StatusDraft
	exp.CreatedAt = now
	writeJSON(w, http.StatusCreated, exp)
}

func (h *Handler) listExperiments(w http.ResponseWriter, r *http.Request) {
	rows, err := h.db.QueryContext(r.Context(),
		`SELECT id, name, method, campaign_id, treatment_pct, targeting, primary_metric,
		        start_at, end_at, status, created_at
		 FROM incrementality_experiments ORDER BY id DESC LIMIT 100`)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	defer rows.Close()

	var exps []experiment.Experiment
	for rows.Next() {
		var e experiment.Experiment
		if err := rows.Scan(&e.ID, &e.Name, &e.Method, &e.CampaignID, &e.TreatmentPct,
			&e.Targeting, &e.PrimaryMetric, &e.StartAt, &e.EndAt, &e.Status, &e.CreatedAt); err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		exps = append(exps, e)
	}
	writeJSON(w, http.StatusOK, exps)
}

func (h *Handler) getExperiment(w http.ResponseWriter, r *http.Request, id int64) {
	exp, err := h.loadExperiment(r.Context(), id)
	if err == sql.ErrNoRows {
		writeError(w, http.StatusNotFound, "experiment not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, exp)
}

func (h *Handler) updateStatus(w http.ResponseWriter, r *http.Request, id int64) {
	var req struct {
		Status experiment.Status `json:"status"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid body")
		return
	}
	if req.Status != experiment.StatusRunning && req.Status != experiment.StatusStopped {
		writeError(w, http.StatusBadRequest, "status must be running or stopped")
		return
	}

	var query string
	if req.Status == experiment.StatusRunning {
		query = `UPDATE incrementality_experiments SET status = $1, start_at = NOW() WHERE id = $2`
	} else {
		query = `UPDATE incrementality_experiments SET status = $1, end_at = NOW() WHERE id = $2`
	}
	if _, err := h.db.ExecContext(r.Context(), query, string(req.Status), id); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": string(req.Status)})
}

func (h *Handler) assignUnit(w http.ResponseWriter, r *http.Request, id int64) {
	var req experiment.AssignRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid body")
		return
	}

	exp, err := h.loadExperiment(r.Context(), id)
	if err == sql.ErrNoRows {
		writeError(w, http.StatusNotFound, "experiment not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if exp.Status != experiment.StatusRunning {
		writeError(w, http.StatusBadRequest, "experiment is not running")
		return
	}

	var assignment *experiment.Assignment
	switch exp.Method {
	case experiment.MethodHoldout:
		assignment, err = h.holdout.GetOrAssign(r.Context(), exp, req.UserID)
	case experiment.MethodGeo:
		assignment, err = h.geo.GetOrAssignByGeo(r.Context(), exp, req.Geo)
	case experiment.MethodGhost:
		assignment, err = h.ghost.GetOrAssign(r.Context(), exp, req.UserID)
	default:
		writeError(w, http.StatusBadRequest, "unsupported method")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	resp := experiment.AssignResponse{
		ExperimentID: id,
		Group:        assignment.GroupName,
		ShouldShowAd: assignment.GroupName == experiment.GroupTreatment,
		RecordGhost:  assignment.GroupName == experiment.GroupControl && exp.Method == experiment.MethodGhost,
	}

	metrics.AssignTotal.WithLabelValues(
		strconv.FormatInt(id, 10),
		string(exp.Method),
		string(assignment.GroupName),
	).Inc()

	writeJSON(w, http.StatusOK, resp)
}

func (h *Handler) recordEvent(w http.ResponseWriter, r *http.Request, id int64) {
	var req experiment.EventRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid body")
		return
	}
	metrics.EventTotal.WithLabelValues(strconv.FormatInt(id, 10), req.EventType).Inc()
	writeJSON(w, http.StatusOK, map[string]string{"recorded": "ok"})
}

func (h *Handler) getResults(w http.ResponseWriter, r *http.Request, id int64) {
	metric := r.URL.Query().Get("metric")
	if metric == "" {
		metric = "conversion"
	}

	rows, err := h.db.QueryContext(r.Context(),
		`SELECT id, experiment_id, metric_name, treatment_n, treatment_conv,
		        control_n, control_conv, lift, lift_ci_lower, lift_ci_upper,
		        p_value, is_significant, computed_at
		 FROM incrementality_results
		 WHERE experiment_id = $1 AND metric_name = $2
		 ORDER BY computed_at DESC LIMIT 10`,
		id, metric,
	)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	defer rows.Close()

	var results []experiment.Result
	for rows.Next() {
		var res experiment.Result
		if err := rows.Scan(&res.ID, &res.ExperimentID, &res.MetricName,
			&res.TreatmentN, &res.TreatmentConv, &res.ControlN, &res.ControlConv,
			&res.Lift, &res.LiftCILower, &res.LiftCIUpper,
			&res.PValue, &res.IsSignificant, &res.ComputedAt); err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		results = append(results, res)
	}
	writeJSON(w, http.StatusOK, results)
}

func (h *Handler) snapshotResults(w http.ResponseWriter, r *http.Request, id int64) {
	metric := r.URL.Query().Get("metric")
	if metric == "" {
		metric = "conversion"
	}

	rep, err := h.reporter.GenerateReport(r.Context(), id, metric)
	if err != nil {
		writeError(w, http.StatusInternalServerError, fmt.Sprintf("generate report: %v", err))
		return
	}

	result, err := h.reporter.Snapshot(r.Context(), rep)
	if err != nil {
		writeError(w, http.StatusInternalServerError, fmt.Sprintf("snapshot: %v", err))
		return
	}

	metrics.SnapshotTotal.WithLabelValues(strconv.FormatInt(id, 10), metric).Inc()
	writeJSON(w, http.StatusCreated, result)
}

func (h *Handler) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *Handler) loadExperiment(ctx context.Context, id int64) (*experiment.Experiment, error) {
	row := h.db.QueryRowContext(ctx,
		`SELECT id, name, method, campaign_id, treatment_pct, targeting, primary_metric,
		        start_at, end_at, status, created_at
		 FROM incrementality_experiments WHERE id = $1`, id)
	e := &experiment.Experiment{}
	err := row.Scan(&e.ID, &e.Name, &e.Method, &e.CampaignID, &e.TreatmentPct,
		&e.Targeting, &e.PrimaryMetric, &e.StartAt, &e.EndAt, &e.Status, &e.CreatedAt)
	if err != nil {
		return nil, err
	}
	return e, nil
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func nullableJSON(raw json.RawMessage) any {
	if len(raw) == 0 || string(raw) == "null" {
		return nil
	}
	return raw
}

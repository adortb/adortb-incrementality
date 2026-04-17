package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/adortb/adortb-incrementality/internal/experiment"
)

// Client 是供 adortb-adx 调用的增量测试客户端。
// 在 ADX 竞价时，通过此客户端判断用户是否属于 control 组，
// 如果是则记录 ghost bid 而不真正投放广告。
type Client struct {
	baseURL    string
	httpClient *http.Client
}

func New(baseURL string) *Client {
	return &Client{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: 5 * time.Millisecond, // 严格超时，不影响竞价延迟
		},
	}
}

// Assign 获取用户在实验中的分组。
// 超时时返回默认值（treatment），确保广告投放不受影响。
func (c *Client) Assign(ctx context.Context, experimentID int64, req experiment.AssignRequest) (*experiment.AssignResponse, error) {
	body, _ := json.Marshal(req)
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost,
		fmt.Sprintf("%s/v1/experiments/%d/assign", c.baseURL, experimentID),
		bytes.NewReader(body),
	)
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		// 降级：超时或网络错误时默认投放广告（treatment）
		return defaultTreatmentResponse(experimentID), nil
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return defaultTreatmentResponse(experimentID), nil
	}

	var assignResp experiment.AssignResponse
	if err := json.NewDecoder(resp.Body).Decode(&assignResp); err != nil {
		return defaultTreatmentResponse(experimentID), nil
	}
	return &assignResp, nil
}

// RecordGhostBid 记录 control 组的虚拟竞胜事件。
// 异步调用，不阻塞竞价流程。
func (c *Client) RecordGhostBid(ctx context.Context, experimentID int64, unitID string, campaignID int64, wouldHaveWon bool, bidPrice float64) {
	go func() {
		body, _ := json.Marshal(map[string]any{
			"unit_id":        unitID,
			"campaign_id":    campaignID,
			"would_have_won": wouldHaveWon,
			"bid_price":      bidPrice,
		})
		req, err := http.NewRequestWithContext(context.Background(), http.MethodPost,
			fmt.Sprintf("%s/v1/experiments/%d/ghost-bid", c.baseURL, experimentID),
			bytes.NewReader(body),
		)
		if err != nil {
			return
		}
		req.Header.Set("Content-Type", "application/json")
		resp, err := c.httpClient.Do(req)
		if err != nil {
			return
		}
		resp.Body.Close()
	}()
}

func defaultTreatmentResponse(experimentID int64) *experiment.AssignResponse {
	return &experiment.AssignResponse{
		ExperimentID: experimentID,
		Group:        experiment.GroupTreatment,
		ShouldShowAd: true,
		RecordGhost:  false,
	}
}

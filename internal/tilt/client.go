package tilt

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type Client struct {
	baseURL    string
	token      string
	httpClient *http.Client
}

func NewClient(host, token string) *Client {
	if host == "" {
		host = "localhost:10350"
	}
	if token == "" {
		token = discoverToken()
	}
	return &Client{
		baseURL: "http://" + host,
		token:   token,
		httpClient: &http.Client{
			Timeout: 5 * time.Second,
		},
	}
}

// discoverToken returns the token from TILT_TOKEN, falling back to the token
// file that Tilt writes at startup. It returns "" when neither is present.
func discoverToken() string {
	if t := strings.TrimSpace(os.Getenv("TILT_TOKEN")); t != "" {
		return t
	}
	dir := os.Getenv("TILT_DEV_DIR")
	if dir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return ""
		}
		dir = filepath.Join(home, ".tilt-dev")
	}
	b, err := os.ReadFile(filepath.Join(dir, "token"))
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}

// newRequest builds a request with the API token attached. Tilt answers 403
// "missing session token" when the header is absent.
func (c *Client) newRequest(ctx context.Context, method, url string, body io.Reader) (*http.Request, error) {
	req, err := http.NewRequestWithContext(ctx, method, url, body)
	if err != nil {
		return nil, err
	}
	if c.token != "" {
		req.Header.Set("X-Tilt-Token", c.token)
	}
	return req, nil
}

// FetchAll retrieves resources, session, and logs in a single API call.
func (c *Client) FetchAll(ctx context.Context) ([]*Resource, *Session, map[string][]string, error) {
	req, err := c.newRequest(ctx, "GET", c.baseURL+"/api/view", nil)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("creating request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("connecting to tilt at %s: %w", c.baseURL, err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("reading response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, nil, nil, fmt.Errorf("tilt API returned %d: %s", resp.StatusCode, string(body))
	}

	var view apiView
	if err := json.Unmarshal(body, &view); err != nil {
		return nil, nil, nil, fmt.Errorf("parsing response: %w", err)
	}

	logs := make(map[string][]string)
	for _, seg := range view.LogList.Segments {
		name := view.LogList.spanName(seg.SpanID)
		if seg.Text == "" {
			continue
		}
		lines := strings.Split(strings.TrimRight(seg.Text, "\n"), "\n")
		logs[name] = append(logs[name], lines...)
	}

	return view.toResources(), view.toSession(), logs, nil
}

// ToggleDisable toggles a resource between enabled and disabled by PATCHing
// the corresponding UIButton's status. currentlyDisabled flips the action value.
func (c *Client) ToggleDisable(ctx context.Context, name string, currentlyDisabled bool) error {
	action := "on"
	if currentlyDisabled {
		action = "off"
	}
	now := time.Now().UTC().Format("2006-01-02T15:04:05.000000Z")
	payload := fmt.Sprintf(
		`{"status":{"lastClickedAt":%q,"inputs":[{"name":"action","hidden":{"value":%q}}]}}`,
		now, action,
	)
	url := fmt.Sprintf("%s/proxy/apis/tilt.dev/v1alpha1/uibuttons/toggle-%s-disable/status", c.baseURL, name)
	req, err := c.newRequest(ctx, "PATCH", url, strings.NewReader(payload))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/merge-patch+json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("toggle request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("toggle failed (%d): %s", resp.StatusCode, string(body))
	}
	return nil
}

// TriggerResource triggers a build for the named resource.
func (c *Client) TriggerResource(ctx context.Context, name string) error {
	payload := fmt.Sprintf(`{"manifest_names":[%q],"build_reason":1}`, name)
	req, err := c.newRequest(ctx, "POST", c.baseURL+"/api/trigger", strings.NewReader(payload))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("trigger request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("trigger failed (%d): %s", resp.StatusCode, string(body))
	}
	return nil
}


// --- API response types ---

type apiView struct {
	UiSession   apiSession    `json:"uiSession"`
	UiResources []apiResource `json:"uiResources"`
	LogList     apiLogList    `json:"logList"`
}

type apiSession struct {
	Status apiSessionStatus `json:"status"`
}

type apiSessionStatus struct {
	TiltStartTime string `json:"tiltStartTime"`
	Running       bool   `json:"running"`
}

type apiResource struct {
	Metadata apiMetadata     `json:"metadata"`
	Status   apiResStatus    `json:"status"`
}

type apiMetadata struct {
	Name string `json:"name"`
}

type apiResStatus struct {
	RuntimeStatus     string            `json:"runtimeStatus"`
	UpdateStatus      string            `json:"updateStatus"`
	BuildHistory      []apiBuildRecord  `json:"buildHistory"`
	CurrentBuild      *apiBuildRecord   `json:"currentBuild"`
	EndpointLinks     []apiEndpoint     `json:"endpointLinks"`
	DisableStatus     *apiDisableStatus `json:"disableStatus"`
	LastDeployTime    string            `json:"lastDeployTime"`
	TriggerMode       int               `json:"triggerMode"`
	K8sResourceInfo   *apiK8sInfo       `json:"k8sResourceInfo"`
	LocalResourceInfo *apiLocalInfo     `json:"localResourceInfo"`
	Waiting           *apiWaiting       `json:"waiting"`
	Order             int               `json:"order"`
	Specs             []apiSpec         `json:"specs"`
}

type apiDisableStatus struct {
	State        string `json:"state"`
	EnabledCount int    `json:"enabledCount"`
}

type apiSpec struct {
	ID   string `json:"id"`
	Type string `json:"type"`
}

type apiBuildRecord struct {
	StartTime      string `json:"startTime"`
	FinishTime     string `json:"finishTime"`
	Error          string `json:"error"`
	IsCrashRebuild bool   `json:"isCrashRebuild"`
}

type apiEndpoint struct {
	URL  string `json:"url"`
	Name string `json:"name"`
}

type apiK8sInfo struct {
	PodName     string `json:"podName"`
	PodStatus   string `json:"podStatus"`
	PodRestarts int    `json:"podRestarts"`
}

type apiLocalInfo struct {
	PID    int64 `json:"pid"`
	IsTest bool  `json:"isTest"`
}

type apiWaiting struct {
	Reason string `json:"reason"`
}

type apiLogList struct {
	Spans    map[string]apiLogSpan `json:"spans"`
	Segments []apiLogSegment       `json:"segments"`
}

type apiLogSpan struct {
	ManifestName string `json:"manifestName"`
}

type apiLogSegment struct {
	SpanID string `json:"spanId"`
	Text   string `json:"text"`
	Time   string `json:"time"`
	Level  string `json:"level"`
}

func resourceTypeFromSpecs(r apiResource) string {
	name := r.Metadata.Name
	if name == "(Tiltfile)" || strings.HasPrefix(name, "(") {
		return "tiltfile"
	}
	for _, spec := range r.Status.Specs {
		switch spec.Type {
		case "k8s":
			return "k8s"
		case "local":
			return "local"
		case "docker-compose":
			return "dc"
		}
	}
	// Fallback: check if it has k8s info
	if r.Status.K8sResourceInfo != nil && r.Status.K8sResourceInfo.PodName != "" {
		return "k8s"
	}
	return "local"
}

func (l *apiLogList) spanName(spanID string) string {
	if span, ok := l.Spans[spanID]; ok {
		return span.ManifestName
	}
	return "_global"
}

func (v *apiView) toSession() *Session {
	s := &Session{}
	if t, err := time.Parse(time.RFC3339Nano, v.UiSession.Status.TiltStartTime); err == nil {
		s.StartTime = t
	}
	return s
}

func (v *apiView) toResources() []*Resource {
	resources := make([]*Resource, 0, len(v.UiResources))
	for _, r := range v.UiResources {
		res := &Resource{
			Name:          r.Metadata.Name,
			RuntimeStatus: RuntimeStatus(r.Status.RuntimeStatus),
			UpdateStatus:  UpdateStatus(r.Status.UpdateStatus),
			TriggerMode:   r.Status.TriggerMode,
		}

		if r.Status.DisableStatus != nil {
			res.DisableStatus = r.Status.DisableStatus.State
		}

		if t, err := time.Parse(time.RFC3339Nano, r.Status.LastDeployTime); err == nil {
			res.LastDeployTime = t
		}

		for _, ep := range r.Status.EndpointLinks {
			res.Endpoints = append(res.Endpoints, ep.URL)
		}

		// Determine resource type from specs (more reliable than checking info objects)
		res.ResourceType = resourceTypeFromSpecs(r)

		if r.Status.K8sResourceInfo != nil {
			res.PodName = r.Status.K8sResourceInfo.PodName
			res.PodStatus = r.Status.K8sResourceInfo.PodStatus
			res.PodRestarts = r.Status.K8sResourceInfo.PodRestarts
		}

		for _, b := range r.Status.BuildHistory {
			br := BuildRecord{
				Error:        b.Error,
				IsCrashBuild: b.IsCrashRebuild,
			}
			if t, err := time.Parse(time.RFC3339Nano, b.StartTime); err == nil {
				br.StartTime = t
			}
			if t, err := time.Parse(time.RFC3339Nano, b.FinishTime); err == nil {
				br.FinishTime = t
			}
			res.BuildHistory = append(res.BuildHistory, br)
		}

		if r.Status.CurrentBuild != nil && r.Status.CurrentBuild.StartTime != "" {
			cb := &BuildRecord{
				Error: r.Status.CurrentBuild.Error,
			}
			if t, err := time.Parse(time.RFC3339Nano, r.Status.CurrentBuild.StartTime); err == nil {
				cb.StartTime = t
			}
			res.CurrentBuild = cb
		}

		resources = append(resources, res)
	}
	return resources
}

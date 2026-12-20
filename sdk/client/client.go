// Package client 调用 Casdoor 接口，目前提供策略导出（/api/get-permission-policies）。
package client

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const defaultTimeout = 10 * time.Second

// Config 是访问 Casdoor 的配置。ClientID、ClientSecret 用业务系统在 Casdoor 中对应应用的凭证，
// 该应用必须属于 Organization，否则 Casdoor 会拒绝读取。
type Config struct {
	Endpoint     string       // Casdoor 地址，例如 http://casdoor:8000
	ClientID     string       // 应用 ClientId
	ClientSecret string       // 应用 ClientSecret
	Organization string       // 组织名，例如 zamloan
	HTTPClient   *http.Client // 为空时使用超时 10 秒的默认客户端
}

// PermissionPolicies 对应 Casdoor 策略导出接口返回的 data。
type PermissionPolicies struct {
	Owner            string     `json:"owner"`
	Domain           string     `json:"domain"`
	Model            string     `json:"model"`
	ModelText        string     `json:"modelText"`
	PermissionIds    []string   `json:"permissionIds"`
	Policies         [][]string `json:"policies"`
	GroupingPolicies [][]string `json:"groupingPolicies"`
	Version          string     `json:"version"`
	NotModified      bool       `json:"notModified"`
}

// Client 是 Casdoor 接口客户端，可并发使用。
type Client struct {
	cfg  Config
	http *http.Client
}

// New 校验配置并创建客户端。
func New(cfg Config) (*Client, error) {
	cfg.Endpoint = strings.TrimRight(strings.TrimSpace(cfg.Endpoint), "/")
	if cfg.Endpoint == "" || cfg.ClientID == "" || cfg.ClientSecret == "" || cfg.Organization == "" {
		return nil, errors.New("casdoor client: endpoint, clientID, clientSecret and organization are required")
	}
	if _, err := url.ParseRequestURI(cfg.Endpoint); err != nil {
		return nil, fmt.Errorf("casdoor client: invalid endpoint: %w", err)
	}
	httpClient := cfg.HTTPClient
	if httpClient == nil {
		httpClient = &http.Client{Timeout: defaultTimeout}
	}
	return &Client{cfg: cfg, http: httpClient}, nil
}

// casdoorResponse 是 Casdoor 接口的统一返回结构。
type casdoorResponse struct {
	Status string          `json:"status"`
	Msg    string          `json:"msg"`
	Data   json.RawMessage `json:"data"`
}

// GetPermissionPolicies 拉取本组织 domain 域的策略。version 为调用方已有的版本号，
// 未变化时返回的 NotModified 为 true，且不带规则。
func (c *Client) GetPermissionPolicies(ctx context.Context, domain string, version string) (*PermissionPolicies, error) {
	q := url.Values{}
	q.Set("owner", c.cfg.Organization)
	if domain != "" {
		q.Set("domain", domain)
	}
	if version != "" {
		q.Set("version", version)
	}

	var res PermissionPolicies
	if err := c.get(ctx, "/api/get-permission-policies", q, &res); err != nil {
		return nil, err
	}
	return &res, nil
}

func (c *Client) get(ctx context.Context, path string, query url.Values, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.cfg.Endpoint+path+"?"+query.Encode(), nil)
	if err != nil {
		return fmt.Errorf("casdoor %s: build request: %w", path, err)
	}
	req.SetBasicAuth(c.cfg.ClientID, c.cfg.ClientSecret)

	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("casdoor %s: %w", path, err)
	}
	defer func() { _ = resp.Body.Close() }()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 32<<20))
	if err != nil {
		return fmt.Errorf("casdoor %s: read body: %w", path, err)
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("casdoor %s: http status %d", path, resp.StatusCode)
	}

	var cr casdoorResponse
	if err := json.Unmarshal(body, &cr); err != nil {
		return fmt.Errorf("casdoor %s: decode response: %w", path, err)
	}
	if cr.Status != "ok" {
		return fmt.Errorf("casdoor %s: %s", path, cr.Msg)
	}
	if err := json.Unmarshal(cr.Data, out); err != nil {
		return fmt.Errorf("casdoor %s: decode data: %w", path, err)
	}
	return nil
}

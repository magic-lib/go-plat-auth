// Package client 调用 Casdoor 接口，目前提供策略导出（/api/get-permission-policies）。
package client

import (
	"bytes"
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
// 该应用必须属于实际组织（见 OrganizationName），否则 Casdoor 会拒绝读取。
type Config struct {
	Endpoint     string       // Casdoor 地址，例如 http://casdoor:8000
	ClientID     string       // 应用 ClientId
	ClientSecret string       // 应用 ClientSecret
	Organization string       // 组织名，例如 zamloan
	Env          string       // 环境，例如 test、pro、release；非空时实际组织为「Organization-Env」，为空时就是 Organization
	HTTPClient   *http.Client // 为空时使用超时 10 秒的默认客户端
}

// OrganizationName 返回组织在 Casdoor 中的实际名称：env 为空时是 org，否则是「org-env」，例如 zamloan-test。
// env 原样使用，不做转换。
func OrganizationName(org string, env string) string {
	if env == "" {
		return org
	}
	return org + "-" + env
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
	// LoginOrganizations 是已获准使用其账号的组织（账号共享），按申请顺序
	LoginOrganizations []string `json:"loginOrganizations"`
	// LoginMode 是账号模式：Mixed（默认，本组织账号和共享账号都可用）或 Exclusive（有共享时只用共享账号）
	LoginMode string `json:"loginMode"`
	// UserOrganizations 是规则里用户可以来自的组织，按查找顺序（Mixed 时本组织在前）
	UserOrganizations []string `json:"userOrganizations"`
	Version           string   `json:"version"`
	NotModified       bool     `json:"notModified"`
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

// Owner 返回实际使用的组织名（含环境），例如 zamloan-test。
func (c *Client) Owner() string {
	return OrganizationName(c.cfg.Organization, c.cfg.Env)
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
	q.Set("owner", c.Owner())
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

// MenuItem 是登记到 Casdoor 的一个菜单（或按钮）编码，用于权限页的下拉选择。
type MenuItem struct {
	Code       string `json:"code"`
	Name       string `json:"name"`
	ParentCode string `json:"parentCode,omitempty"`
}

// RegisterMenuItems 用 items 替换本组织 domain 域里业务系统登记的菜单编码（新增的加上，没传的删除），
// 返回实际登记的数量。手工添加的编码保留，items 里同名的跳过不计数。items 为空会清空该域里业务系统登记的部分。
func (c *Client) RegisterMenuItems(ctx context.Context, domain string, items []MenuItem) (int, error) {
	if domain == "" {
		return 0, errors.New("client: domain is required")
	}
	if items == nil {
		items = []MenuItem{}
	}
	body := struct {
		Owner  string     `json:"owner"`
		Domain string     `json:"domain"`
		Items  []MenuItem `json:"items"`
	}{Owner: c.Owner(), Domain: domain, Items: items}

	var count int
	if err := c.do(ctx, http.MethodPost, "/api/register-menu-items", nil, body, &count); err != nil {
		return 0, err
	}
	return count, nil
}

// ApiItem 是登记到 Casdoor 的一个接口（方法 + 路径），用于权限页「接口」资源类型的下拉选择：
// 路径是权限的资源，方法是动作。路径用路由模板（如 /api/credit/:id），与中间件的 keyMatch2 判定一致。
type ApiItem struct {
	Method string `json:"method"`
	Path   string `json:"path"`
	Name   string `json:"name,omitempty"`
}

// RegisterApiItems 用 items 替换本组织 domain 域里 module 模块由业务系统登记的接口（新增的加上，没传的删除），
// 返回实际登记的数量。其他模块不受影响；手工添加的同一接口保留，items 里的跳过不计数。
// items 为空会清空该模块里业务系统登记的接口。module 必填。
func (c *Client) RegisterApiItems(ctx context.Context, domain string, module string, items []ApiItem) (int, error) {
	if domain == "" {
		return 0, errors.New("client: domain is required")
	}
	if strings.TrimSpace(module) == "" {
		return 0, errors.New("client: module is required")
	}
	if items == nil {
		items = []ApiItem{}
	}
	body := struct {
		Owner  string    `json:"owner"`
		Domain string    `json:"domain"`
		Module string    `json:"module"`
		Items  []ApiItem `json:"items"`
	}{Owner: c.Owner(), Domain: domain, Module: module, Items: items}

	var count int
	if err := c.do(ctx, http.MethodPost, "/api/register-api-items", nil, body, &count); err != nil {
		return 0, err
	}
	return count, nil
}

func (c *Client) get(ctx context.Context, path string, query url.Values, out any) error {
	return c.do(ctx, http.MethodGet, path, query, nil, out)
}

// do 发送请求并解析 Casdoor 的统一返回；in 不为空时以 JSON 作为请求体。
func (c *Client) do(ctx context.Context, method string, path string, query url.Values, in any, out any) error {
	target := c.cfg.Endpoint + path
	if len(query) > 0 {
		target += "?" + query.Encode()
	}
	var reqBody io.Reader
	if in != nil {
		b, err := json.Marshal(in)
		if err != nil {
			return fmt.Errorf("casdoor %s: encode body: %w", path, err)
		}
		reqBody = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, target, reqBody)
	if err != nil {
		return fmt.Errorf("casdoor %s: build request: %w", path, err)
	}
	req.SetBasicAuth(c.cfg.ClientID, c.cfg.ClientSecret)
	if in != nil {
		req.Header.Set("Content-Type", "application/json")
	}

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

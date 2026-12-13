package main

import (
	"fmt"
	"github.com/zeromicro/go-zero/tools/goctl/api/parser"
	"github.com/zeromicro/go-zero/tools/goctl/api/spec"
	"gopkg.in/yaml.v3"
	"net"
	"net/url"
	"os"
	"path"
	"slices"
	"sort"
	"strconv"
	"strings"
)

type config struct {
	bearerHandlers map[string]bool
	Project        struct{ Name, Version string }
	Default        string `yaml:"default_environment"`
	Environments   map[string]struct {
		Name string
		URL  string `yaml:"base_url"`
	}
	Headers, Groups, Auth map[string]string
	HeaderOverrides       map[string]map[string]string `yaml:"header_overrides"`
	BearerMiddleware      []string                     `yaml:"bearer_middleware"`
	Platform              []string                     `yaml:"required_platform"`
	Examples              M
	Enums                 map[string][]any
}

// keys 按字典序返回所有字符串键。
func keys[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// servers 校验各环境的服务地址，并把默认环境排在首位。
func (c config) servers() ([]M, error) {
	if _, ok := c.Environments[c.Default]; !ok {
		return nil, fmt.Errorf("缺少默认环境 %q", c.Default)
	}
	var list []M
	for _, id := range keys(c.Environments) {
		env := c.Environments[id]
		if env.URL == "auto" {
			data, e := os.ReadFile("api-gateway/etc/main-api.yaml")
			if e != nil {
				return nil, e
			}
			var gw struct {
				Host string `yaml:"Host"`
				Port int    `yaml:"Port"`
			}
			if yaml.Unmarshal(data, &gw) != nil || gw.Port < 1 || gw.Port > 65535 {
				return nil, fmt.Errorf("无法读取网关 Host/Port")
			}
			if gw.Host == "" || gw.Host == "0.0.0.0" || gw.Host == "::" {
				gw.Host = "127.0.0.1"
			}
			env.URL = "http://" + net.JoinHostPort(gw.Host, strconv.Itoa(gw.Port))
		}
		u, e := url.Parse(env.URL)
		if e != nil || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || (u.Scheme != "https" && u.Scheme != "http") {
			return nil, fmt.Errorf("环境 %s 的 base_url 无效", id)
		}
		item := M{"url": strings.TrimRight(env.URL, "/"), "description": env.Name}
		if id == c.Default {
			list = append([]M{item}, list...)
		} else {
			list = append(list, item)
		}
	}
	return list, nil
}

// routePath 合并路由前缀和路径，将 :id 这类参数转换为 {id}。
func routePath(prefix, p string) string {
	parts := strings.Split(path.Join("/", prefix, p), "/")
	for i, s := range parts {
		if strings.HasPrefix(s, ":") {
			parts[i] = "{" + s[1:] + "}"
		}
	}
	return strings.Join(parts, "/")
}

// generate 读取文档配置和网关接口定义，生成 OpenAPI 文档。
func generate(file string) (doc M, err error) {
	// Invalid edits must not bring down the watcher.
	defer func() {
		if v := recover(); v != nil {
			doc = nil
			err = fmt.Errorf("解析失败 %v", v)
		}
	}()
	var c config
	data, e := os.ReadFile(file)
	if e != nil {
		return nil, e
	}
	if e = yaml.Unmarshal(data, &c); e != nil {
		return nil, e
	}
	servers, e := c.servers()
	if e != nil {
		return nil, e
	}
	api, e := parser.Parse("api-gateway/app.api")
	if e != nil {
		return nil, e
	}
	c.bearerHandlers = bearerHandlers()
	b := builder{c, map[string]spec.DefineStruct{}}
	for _, t := range api.Types {
		if d, ok := t.(spec.DefineStruct); ok {
			b.defs[d.Name()] = d
		}
	}
	paths := M{}
	ids := map[string]bool{}
	for _, g := range api.Service.Groups {
		attrs := g.Annotation.Properties
		prefix := attrs["prefix"]
		group := c.Groups[prefix]
		if group == "" {
			group = attrs["group"]
		}
		if group == "" {
			group = "默认"
		}
		for _, r := range g.Routes {
			p := routePath(prefix, r.Path)
			method := strings.ToLower(r.Method)
			if paths[p] == nil {
				paths[p] = M{}
			}
			item := paths[p].(M)
			if ids[r.Handler] || item[method] != nil {
				return nil, fmt.Errorf("重复接口 %s %s %s", r.Handler, method, p)
			}
			ids[r.Handler] = true
			op, e := b.operation(r, method, group, attrs)
			if e != nil {
				return nil, fmt.Errorf("%s: %w", r.Handler, e)
			}
			item[method] = op
		}
	}
	if len(paths) == 0 {
		return nil, fmt.Errorf("没有接口，保留上次文档")
	}
	return M{"openapi": "3.0.3", "info": M{"title": c.Project.Name, "version": c.Project.Version}, "servers": servers, "paths": paths,
		"components": M{"securitySchemes": M{"BearerAuth": M{"type": "http", "scheme": "bearer", "bearerFormat": "JWT"}}}}, nil
}

// operation 为单条路由生成鉴权、请求参数和响应说明。
func (b builder) operation(r spec.Route, method, group string, attrs map[string]string) (M, error) {
	title := clean(r.AtDoc.Text)
	if title == "" {
		title = clean(r.AtDoc.Properties["summary"])
	}
	if title == "" {
		title = r.Handler
	}
	op := M{"operationId": r.Handler, "tags": []string{group}, "summary": title}
	if desc := clean(r.AtDoc.Properties["desc"]); desc != "" {
		op["description"] = desc
	}
	mode := b.cfg.Auth[r.Handler]
	hasAuth := attrs["jwt"] != "" || b.cfg.bearerHandlers[r.Handler]
	for _, mw := range strings.Split(attrs["middleware"], ",") {
		if slices.Contains(b.cfg.BearerMiddleware, strings.TrimSpace(mw)) {
			hasAuth = true
		}
	}
	if mode == "" && hasAuth {
		mode = "bearer"
	}
	if mode == "" {
		mode = b.cfg.Auth[attrs["prefix"]]
	}
	switch mode {
	case "bearer":
		op["security"] = []M{{"BearerAuth": []string{}}}
	case "public":
		op["security"] = []M{}
	case "":
		op["x-auth-review"] = true
	default:
		return nil, fmt.Errorf("未识别的鉴权配置 %q", mode)
	}
	q := request{method: method}
	if r.RequestType != nil {
		d, ok := b.defs[r.RequestType.Name()]
		if !ok {
			return nil, fmt.Errorf("请求必须是已声明的结构体")
		}
		s, e := b.object(d.Name(), d.Members, []string{d.Name()}, &q)
		if e != nil {
			return nil, e
		}
		if q.media != "" {
			op["requestBody"] = M{"required": s["required"] != nil, "content": content(q.media, s)}
		}
	}
	headers := map[string]string{}
	for _, src := range []map[string]string{b.cfg.Headers, b.cfg.HeaderOverrides[attrs["prefix"]], b.cfg.HeaderOverrides[r.Handler]} {
		for k, v := range src {
			if v == "" {
				delete(headers, k)
			} else {
				headers[k] = v
			}
		}
	}
	for _, k := range keys(headers) {
		if slices.ContainsFunc(q.params, func(p M) bool { return p["in"] == "header" && strings.EqualFold(p["name"].(string), k) }) {
			continue
		}
		required := k == "X-Platform" && slices.Contains(b.cfg.Platform, r.Handler)
		schema := M{"type": "string", "default": headers[k]}
		if k == "X-Platform" {
			schema["enum"] = []string{"web", "android", "ios"}
		}
		q.params = append(q.params, M{"in": "header", "name": k, "schema": schema, "example": headers[k], "required": required})
	}
	if len(q.params) > 0 {
		op["parameters"] = q.params
	}
	ok := M{"description": "成功"}
	if r.ResponseType != nil {
		s, e := b.schema(r.ResponseType, nil)
		if e != nil {
			return nil, e
		}
		ok["content"] = content("application/json", successSchema(s))
	}
	op["responses"] = M{"200": ok, "default": M{"description": "业务错误示例，实际响应以网关为准", "content": M{"application/json": M{"example": M{"code": 500001, "msg": "服务器内部错误", "data": nil}}}}}
	return op, nil
}

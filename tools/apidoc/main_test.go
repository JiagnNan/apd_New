package main

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestAPD 核对接口文档中的路由、鉴权要求和响应示例。
func TestAPD(t *testing.T) {
	t.Chdir("../..")
	doc, e := generate("tools/apidoc/config.example.yaml")
	if e != nil {
		t.Fatal(e)
	}
	ops := operations(doc)
	routes, e := registered()
	if e != nil {
		t.Fatal(e)
	}
	for key, field := range map[string]string{
		"POST /api/v1/auth/sendCode":      "codeType",
		"POST /api/v1/auth/login":         "accessToken",
		"POST /api/v1/auth/register":      "refreshToken",
		"POST /api/v1/im/userSig/refresh": "imUserSig",
	} {
		if !routes[key] || ops[key] == nil {
			t.Fatal(key)
		}
		responses := ops[key]["responses"].(M)
		media := responses["200"].(M)["content"].(M)["application/json"].(M)
		props := media["schema"].(M)["properties"].(M)
		example := media["example"].(M)
		if len(props) != 3 || props["code"] == nil || props["msg"] == nil || props["data"].(M)["properties"].(M)[field] == nil {
			t.Fatalf("%s 缺少 data.%s 定义", key, field)
		}
		if len(example) != 3 || example["code"] != 200 || example["msg"] != "SUCCESS" || example["data"].(M)[field] == nil {
			t.Fatalf("%s 成功示例与 response.Success 不一致", key)
		}
		failure := responses["default"].(M)["content"].(M)["application/json"].(M)["example"].(M)
		if failure["code"] != 500001 || failure["data"] != nil {
			t.Fatalf("%s 错误响应被重复包装", key)
		}
	}
	im := ops["POST /api/v1/im/userSig/refresh"]
	if len(im["security"].([]M)) != 1 || im["requestBody"] != nil {
		t.Fatal(im)
	}
	login := ops["POST /api/v1/auth/login"]
	if len(login["security"].([]M)) != 0 {
		t.Fatal(login)
	}
	op := ops["POST /api/v1/auth/sendCode"]
	body := op["requestBody"].(M)["content"].(M)["application/json"].(M)
	if body["example"].(M)["codeType"] != "2" {
		t.Fatal(body)
	}
	md := string(markdown(doc))
	if !strings.Contains(md, "data.accessToken (string)") || !strings.Contains(md, "data.sentType (string)") {
		t.Fatal("Markdown 缺少业务字段说明")
	}
	if strings.Contains(md, "控制字符") {
		t.Fatal("过时的字段说明")
	}
}

// TestRefresh 验证有效改动能刷新文档，解析失败时保留上一版。
func TestRefresh(t *testing.T) {
	tmp, err := os.MkdirTemp(".", ".apidoc-test-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.RemoveAll(tmp); err != nil {
			t.Error(err)
		}
	})
	for _, file := range []string{"tools/apidoc/config.example.yaml", "api-gateway/internal/handler/routes.go", "commonlib/errorx/code.go"} {
		data, e := os.ReadFile("../../" + file)
		if e != nil {
			t.Fatal(e)
		}
		dest := filepath.Join(tmp, file)
		if e = os.MkdirAll(filepath.Dir(dest), 0755); e != nil {
			t.Fatal(e)
		}
		if e = os.WriteFile(dest, data, 0644); e != nil {
			t.Fatal(e)
		}
	}
	t.Chdir(tmp)
	put := func(file, data string) {
		t.Helper()
		p := "api-gateway/" + file
		if e := os.MkdirAll(filepath.Dir(p), 0755); e != nil {
			t.Fatal(e)
		}
		if e := os.WriteFile(p, []byte(data), 0644); e != nil {
			t.Fatal(e)
		}
	}
	put("etc/main-api.yaml", "Host: 0.0.0.0\nPort: 7777\n")
	put("app.api", "syntax = \"v1\"\nimport \"sample.api\"\n")
	sample := "syntax = \"v1\"\ntype Query {\n ID int64 `path:\"id\"`\n Page int `form:\"page,optional\"`\n}\ntype Item {\n Title string `json:\"title\"`\n}\ntype Result {\n Items []Item `json:\"items\"`\n}\n@server (\n prefix: /test\n jwt: Auth\n)\nservice sample-api {\n @handler Find\n get /find/:id (Query) returns (Result)\n}\n"
	put("sample.api", sample)
	if e := build(true); e != nil {
		t.Fatal(e)
	}
	get := func() string {
		w := httptest.NewRecorder()
		handler().ServeHTTP(w, httptest.NewRequest("GET", "/openapi.json", nil))
		if w.Code != 200 || !json.Valid(w.Body.Bytes()) {
			t.Fatal(w.Code)
		}
		return w.Body.String()
	}
	first := get()
	for _, v := range []string{"127.0.0.1:7777", "/test/find/{id}", "\"in\": \"query\"", "\"in\": \"path\"", "\"items\"", "\"title\"", "\"BearerAuth\": []"} {
		if !strings.Contains(first, v) {
			t.Fatal(v)
		}
	}
	sig, e := signature()
	if e != nil {
		t.Fatal(e)
	}
	put("sample.api", "invalid syntax")
	if e := build(true); e == nil || get() != first {
		t.Fatal("invalid edit replaced valid document")
	}
	put("sample.api", strings.ReplaceAll(sample, "/find/", "/search/"))
	next, e := signature()
	if e != nil || sig == next {
		t.Fatal("change not detected")
	}
	if e = build(true); e != nil {
		t.Fatal(e)
	}
	if !strings.Contains(get(), "/test/search/{id}") {
		t.Fatal("stale document")
	}
	// Same method and path. Replace a nested response property and change a query parameter type.
	changed := strings.ReplaceAll(sample, "/find/", "/search/")
	changed = strings.Replace(changed, "Title string `json:\"title\"`", "Count int64 `json:\"count\"`", 1)
	changed = strings.Replace(changed, "Page int", "Page string", 1)
	put("sample.api", changed)
	if e = build(true); e != nil {
		t.Fatal(e)
	}
	var updated M
	if e = json.Unmarshal([]byte(get()), &updated); e != nil {
		t.Fatal(e)
	}
	op := operations(updated)["GET /test/search/{id}"]
	raw, _ := json.Marshal(op)
	if strings.Contains(string(raw), "\"title\"") || !strings.Contains(string(raw), "\"count\"") {
		t.Fatal("nested field replacement failed")
	}
	for _, p := range op["parameters"].([]any) {
		param := p.(M)
		if param["name"] == "page" && param["schema"].(M)["type"] != "string" {
			t.Fatal("query type did not change")
		}
	}
}

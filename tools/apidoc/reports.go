package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strconv"
	"strings"
)

// literal 从 Go 表达式中提取字面量或选择器名称。
func literal(x ast.Expr) string {
	if lit, ok := x.(*ast.BasicLit); ok {
		if lit.Kind == token.INT {
			return lit.Value
		}
		s, _ := strconv.Unquote(lit.Value)
		return s
	}
	if sel, ok := x.(*ast.SelectorExpr); ok {
		return sel.Sel.Name
	}
	return ""
}

// Only infer Bearer when the handler explicitly mentions both header and scheme.
// More complex authentication in business code needs an explicit configuration.
func bearerHandlers() map[string]bool {
	out := map[string]bool{}
	_ = filepath.WalkDir("api-gateway/internal/handler", func(p string, d fs.DirEntry, e error) error {
		if e != nil || d.IsDir() || !strings.HasSuffix(p, "handler.go") {
			return nil
		}
		src, e := parser.ParseFile(token.NewFileSet(), p, nil, 0)
		if e != nil {
			return nil
		}
		for _, decl := range src.Decls {
			f, ok := decl.(*ast.FuncDecl)
			if !ok || !strings.HasSuffix(f.Name.Name, "Handler") || f.Body == nil {
				continue
			}
			header, bearer := false, false
			ast.Inspect(f.Body, func(n ast.Node) bool {
				if s, ok := n.(*ast.BasicLit); ok {
					v := strings.TrimSpace(literal(s))
					header = header || strings.EqualFold(v, "Authorization")
					bearer = bearer || strings.EqualFold(v, "Bearer")
				}
				return true
			})
			if header && bearer {
				out[strings.TrimSuffix(f.Name.Name, "Handler")] = true
			}
		}
		return nil
	})
	return out
}

// errorTable 从业务错误定义生成 Markdown 错误码表。
func errorTable() ([]byte, error) {
	src, e := parser.ParseFile(token.NewFileSet(), "commonlib/errorx/code.go", nil, 0)
	if e != nil {
		return nil, e
	}
	var buf bytes.Buffer
	fmt.Fprint(&buf, "# 公共错误码\n\n|业务码|HTTP 常量|名称|说明|\n|---|---|---|---|\n")
	ast.Inspect(src, func(n ast.Node) bool {
		v, ok := n.(*ast.ValueSpec)
		if !ok || len(v.Values) != 1 {
			return true
		}
		call, ok := v.Values[0].(*ast.CallExpr)
		if !ok || len(call.Args) < 3 {
			return false
		}
		id, ok := call.Fun.(*ast.Ident)
		if !ok || id.Name != "NewRpcError" {
			return false
		}
		fmt.Fprintf(&buf, "|%s|%s|%s|%s|\n", literal(call.Args[1]), literal(call.Args[0]), v.Names[0], strings.ReplaceAll(literal(call.Args[2]), "|", "\\|"))
		return false
	})
	return buf.Bytes(), nil
}

// Associate each generated route with its own AddRoutes prefix, including middleware wrappers.
func registered() (map[string]bool, error) {
	src, e := parser.ParseFile(token.NewFileSet(), "api-gateway/internal/handler/routes.go", nil, 0)
	if e != nil {
		return nil, e
	}
	routes := map[string]bool{}
	ast.Inspect(src, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok || literal(call.Fun) != "AddRoutes" || len(call.Args) == 0 {
			return true
		}
		prefix := ""
		for _, a := range call.Args[1:] {
			if c, ok := a.(*ast.CallExpr); ok && literal(c.Fun) == "WithPrefix" && len(c.Args) > 0 {
				prefix = literal(c.Args[0])
			}
		}
		ast.Inspect(call.Args[0], func(x ast.Node) bool {
			obj, ok := x.(*ast.CompositeLit)
			if !ok {
				return true
			}
			fields := map[string]string{}
			for _, el := range obj.Elts {
				if kv, ok := el.(*ast.KeyValueExpr); ok {
					if name, ok := kv.Key.(*ast.Ident); ok {
						fields[name.Name] = literal(kv.Value)
					}
				}
			}
			if fields["Path"] != "" {
				routes[strings.ToUpper(strings.TrimPrefix(fields["Method"], "Method"))+" "+routePath(prefix, fields["Path"])] = true
			}
			return true
		})
		return false
	})
	return routes, nil
}

// operations 按请求方法和路径为文档中的接口建立索引。
func operations(doc M) map[string]M {
	out := map[string]M{}
	paths, _ := doc["paths"].(M)
	for p, v := range paths {
		methods, _ := v.(M)
		for m, raw := range methods {
			if op, ok := raw.(M); ok {
				out[strings.ToUpper(m)+" "+p] = op
			}
		}
	}
	return out
}

// compare 对比新旧接口文档，报告路由差异和待确认的鉴权配置。
func compare(old, current M, actual map[string]bool) {
	before, after := operations(old), operations(current)
	for _, k := range keys(after) {
		a, _ := json.Marshal(before[k])
		b, _ := json.Marshal(after[k])
		switch {
		case before[k] == nil:
			fmt.Println("+", k)
		case !bytes.Equal(a, b):
			fmt.Println("~", k)
		}
		if !actual[k] {
			fmt.Println("网关未注册", k)
		}
		if after[k]["x-auth-review"] == true {
			fmt.Println("请确认鉴权", k)
		}
	}
	for _, k := range keys(before) {
		if after[k] == nil {
			fmt.Println("-", k)
		}
	}
	for _, k := range keys(actual) {
		if after[k] == nil {
			fmt.Println("文档未声明", k)
		}
	}
	fmt.Printf("共 %d 个接口\n", len(after))
}

// markdown 将 OpenAPI 文档转换为带请求和响应示例的 Markdown。
func markdown(doc M) []byte {
	var buf bytes.Buffer
	fmt.Fprintf(&buf, "# %s\n\n[公共错误码](errors.md)\n", doc["info"].(M)["title"])
	ops := operations(doc)
	for _, key := range keys(ops) {
		op := ops[key]
		mode := "公开"
		if op["x-auth-review"] == true {
			mode = "待确认"
		} else if len(op["security"].([]M)) > 0 {
			mode = "Bearer Token"
		}
		fmt.Fprintf(&buf, "\n## %s · %s\n\n%s · %s\n", op["tags"].([]string)[0], op["summary"], key, mode)
		params, _ := op["parameters"].([]M)
		for _, p := range params {
			fmt.Fprintf(&buf, "\n- %s %s（必填 %v）", p["in"], p["name"], p["required"])
		}
		fmt.Fprintln(&buf)
		for _, label := range []string{"请求", "响应"} {
			part, _ := op["requestBody"].(M)
			if label == "响应" {
				part = op["responses"].(M)["200"].(M)
			}
			media, _ := part["content"].(M)
			for typ, raw := range media {
				m := raw.(M)
				data, _ := json.MarshalIndent(m["example"], "", "  ")
				fmt.Fprintf(&buf, "\n### %s示例（%s）\n\n~~~json\n%s\n~~~\n", label, typ, data)
				writeFields(&buf, m["schema"].(M), "")
				fmt.Fprintln(&buf)
			}
		}
	}
	return buf.Bytes()
}

// writeFields 递归输出嵌套对象和数组的字段路径、类型及说明。
func writeFields(buf *bytes.Buffer, schema M, prefix string) {
	if item, ok := schema["items"].(M); ok {
		writeFields(buf, item, strings.TrimSuffix(prefix, ".")+"[].")
		return
	}
	props, _ := schema["properties"].(M)
	for _, field := range keys(props) {
		s := props[field].(M)
		desc, _ := s["description"].(string)
		name := prefix + field
		line := fmt.Sprintf("- %s (%v) %s", name, s["type"], desc)
		fmt.Fprintf(buf, "\n%s", strings.TrimSpace(line))
		writeFields(buf, s, name+".")
	}
}

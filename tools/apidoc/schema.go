package main

import (
	"fmt"
	"github.com/zeromicro/go-zero/tools/goctl/api/spec"
	"slices"
	"strings"
)

type M = map[string]any

// matches 检查示例值的类型是否符合字段定义。
func matches(s M, example any) bool {
	switch example.(type) {
	case string:
		return s["type"] == "string"
	case bool:
		return s["type"] == "boolean"
	case int, int64, uint64:
		return s["type"] == "integer" || s["type"] == "number"
	case float64:
		return s["type"] == "number"
	}
	return false
}

type builder struct {
	cfg  config
	defs map[string]spec.DefineStruct
}

// clean 清除接口说明首尾的空白、引号和行首注释标记。
func clean(s string) string {
	return strings.Trim(strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(s), "//")), "\"")
}

// Each operation carries its own examples, so changes in shared types appear in the route diff.
func (b builder) schema(t spec.Type, stack []string) (M, error) {
	switch v := t.(type) {
	case spec.PointerType:
		return b.schema(v.Type, stack)
	case spec.ArrayType:
		item, e := b.schema(v.Value, stack)
		if e != nil {
			return nil, e
		}
		return M{"type": "array", "items": item, "example": []any{item["example"]}}, nil
	case spec.MapType:
		item, e := b.schema(v.Value, stack)
		if e != nil {
			return nil, e
		}
		return M{"type": "object", "additionalProperties": item, "example": M{"key": item["example"]}}, nil
	case spec.DefineStruct:
		if slices.Contains(stack, v.Name()) {
			return nil, fmt.Errorf("递归类型 %s 暂不支持", v.Name())
		}
		if def, ok := b.defs[v.Name()]; ok {
			v = def
		}
		return b.object(v.Name(), v.Members, append(stack, v.Name()), nil)
	case spec.NestedStruct:
		return b.object(v.Name(), v.Members, stack, nil)
	case spec.InterfaceType:
		return M{"example": M{}}, nil
	}
	switch t.Name() {
	case "bool":
		return M{"type": "boolean", "example": true}, nil
	case "string":
		return M{"type": "string", "example": "example"}, nil
	case "float32", "float64":
		return M{"type": "number", "example": 1.5}, nil
	case "int", "int8", "int16", "int32", "int64", "uint", "uint8", "uint16", "uint32", "uint64", "byte", "rune":
		s := M{"type": "integer", "example": 1}
		if strings.HasSuffix(t.Name(), "64") {
			s["format"] = "int64"
		}
		return s, nil
	}
	return nil, fmt.Errorf("未识别类型 %s", t.Name())
}

type request struct {
	params        []M
	method, media string
}

// object 根据结构体字段生成对象定义和示例，并提取请求参数。
func (b builder) object(name string, members []spec.Member, stack []string, req *request) (M, error) {
	props, example := M{}, M{}
	var required []string
	for _, m := range members {
		if m.IsInline {
			def, ok := b.defs[strings.TrimPrefix(m.Type.Name(), "*")]
			if !ok || slices.Contains(stack, def.Name()) {
				return nil, fmt.Errorf("无法展开 %s", m.Type.Name())
			}
			sub, e := b.object(def.Name(), def.Members, append(stack, def.Name()), req)
			if e != nil {
				return nil, e
			}
			for k, s := range sub["properties"].(M) {
				props[k] = s
				example[k] = sub["example"].(M)[k]
			}
			keys, _ := sub["required"].([]string)
			required = append(required, keys...)
			continue
		}
		field, loc, optional := m.Name, "json", false
		for _, tag := range m.Tags() {
			switch tag.Key {
			case "json", "form", "path", "header", "query":
			default:
				continue
			}
			if req == nil && tag.Key != "json" {
				continue
			}
			loc = tag.Key
			if tag.Name != "" {
				field = tag.Name
			}
			for _, opt := range tag.Options {
				if opt == "optional" || opt == "omitempty" || strings.HasPrefix(opt, "default=") {
					optional = true
				}
			}
			break
		}
		if field == "-" {
			continue
		}
		s, e := b.schema(m.Type, stack)
		if e != nil {
			return nil, e
		}
		desc := clean(m.Comment)
		if desc == "" {
			desc = clean(strings.Join(m.Docs, " "))
		}
		if desc != "" {
			s["description"] = desc
		}
		key := name + "." + field
		enum := b.cfg.Enums[key]
		if slices.ContainsFunc(enum, func(v any) bool { return !matches(s, v) }) {
			fmt.Println("字段类型已变，跳过不匹配的枚举", key)
			enum = nil
		}
		if len(enum) > 0 {
			s["enum"] = enum
			s["example"] = enum[0]
		}
		ex, ok := b.cfg.Examples[key]
		if !ok {
			ex, ok = b.cfg.Examples[field]
		}
		if ok && matches(s, ex) && (len(enum) == 0 || slices.Contains(enum, ex)) {
			s["example"] = ex
		}
		if req != nil {
			if loc == "form" && (req.method == "get" || req.method == "delete" || req.method == "head") {
				loc = "query"
			}
			if loc != "json" && loc != "form" {
				req.params = append(req.params, M{"name": field, "in": loc, "required": loc == "path" || !optional, "schema": s, "description": desc})
				continue
			}
			media := "application/json"
			if loc == "form" {
				media = "application/x-www-form-urlencoded"
			}
			if req.media != "" && req.media != media {
				return nil, fmt.Errorf("%s 同时声明 form 和 JSON，请明确区分请求体和查询参数", name)
			}
			req.media = media
		}
		props[field] = s
		example[field] = s["example"]
		if !optional {
			required = append(required, field)
		}
	}
	obj := M{"type": "object", "properties": props, "example": example}
	if len(required) > 0 {
		obj["required"] = required
	}
	return obj, nil
}

// successSchema 对应网关 SetOkHandler 调用的 response.Success。
// .api 的 returns 只描述 data，保留原结构的必填项、枚举和示例。
func successSchema(data M) M {
	const code, msg = 200, "SUCCESS"
	return M{
		"type":     "object",
		"required": []string{"code", "msg", "data"},
		"properties": M{
			"code": M{"type": "integer", "format": "int32", "enum": []int{code}, "example": code, "description": "业务成功码"},
			"msg":  M{"type": "string", "example": msg, "description": "业务提示信息"},
			"data": data,
		},
		"example": M{"code": code, "msg": msg, "data": data["example"]},
	}
}

// content 按媒体类型封装数据结构和示例值。
func content(media string, s M) M { return M{media: M{"schema": s, "example": s["example"]}} }

package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const output = "docs/generated"
const localConfig = "tools/apidoc/config.yaml"

// configFile 优先使用本地文档配置，文件缺失时使用示例配置。
func configFile() string {
	if _, e := os.Stat(localConfig); os.IsNotExist(e) {
		return "tools/apidoc/config.example.yaml"
	}
	return localConfig
}

// signature 计算文档输入文件的摘要，用于判断是否需要重新生成。
func signature() ([32]byte, error) {
	h := sha256.New()
	add := func(name string) error {
		data, e := os.ReadFile(name)
		if e != nil {
			return e
		}
		fmt.Fprintf(h, "%s:%d:", name, len(data))
		h.Write(data)
		return nil
	}
	for _, p := range []string{configFile(), "api-gateway/etc/main-api.yaml", "api-gateway/internal/handler/routes.go", "commonlib/errorx/code.go"} {
		if e := add(p); e != nil {
			return [32]byte{}, e
		}
	}
	e := filepath.WalkDir("api-gateway", func(p string, entry fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if !entry.IsDir() && (strings.HasSuffix(p, ".api") || strings.HasSuffix(p, "handler.go")) {
			return add(p)
		}
		return nil
	})
	return [32]byte(h.Sum(nil)), e
}

// Write in the destination directory so readers never see half a JSON file.
func publish(name string, data []byte) error {
	f, e := os.CreateTemp(output, ".apidoc-*")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	_, e = f.Write(data)
	closeErr := f.Close()
	if e != nil {
		return e
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), filepath.Join(output, name))
}

// build 核对文档与网关路由，按需写入接口文档和错误码表。
func build(write bool) error {
	doc, e := generate(configFile())
	if e != nil {
		return e
	}
	routes, e := registered()
	if e != nil {
		return e
	}
	errors, e := errorTable()
	if e != nil {
		return e
	}
	var old M
	if data, e := os.ReadFile(output + "/openapi.json"); e == nil {
		if e = json.Unmarshal(data, &old); e != nil {
			return e
		}
	} else if !os.IsNotExist(e) {
		return e
	}
	compare(old, doc, routes)
	if !write {
		return nil
	}
	data, e := json.MarshalIndent(doc, "", "  ")
	if e != nil {
		return e
	}
	if e = os.MkdirAll(output, 0755); e != nil {
		return e
	}
	if e = publish("errors.md", errors); e != nil {
		return e
	}
	if e = publish("api.md", markdown(doc)); e != nil {
		return e
	}
	return publish("openapi.json", append(data, '\n'))
}

// watch 轮询输入文件，在内容变化时重新生成文档。
func watch() {
	var last [32]byte
	for {
		sig, e := signature()
		if e == nil && sig != last {
			last = sig
			e = build(true)
		}
		if e != nil {
			log.Println("保留已有文档", e)
		}
		time.Sleep(time.Second)
	}
}

// handler 提供 OpenAPI、接口说明和错误码表的 HTTP 访问入口。
func handler() http.Handler {
	mux := http.NewServeMux()
	for _, file := range []string{"openapi.json", "api.md", "errors.md"} {
		mux.HandleFunc("GET /"+file, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Cache-Control", "no-store")
			http.ServeFile(w, r, filepath.Join(output, file))
		})
	}
	return mux
}

// main 定位仓库根目录并执行文档生成、对比、监听或预览命令。
func main() {
	root, e := os.Getwd()
	if e != nil {
		log.Fatal(e)
	}
	for {
		if _, e = os.Stat(filepath.Join(root, "api-gateway/app.api")); e == nil {
			break
		}
		parent := filepath.Dir(root)
		if parent == root {
			log.Fatal("请在 APD 仓库内运行")
		}
		root = parent
	}
	if e = os.Chdir(root); e != nil {
		log.Fatal(e)
	}
	cmd := "serve"
	if len(os.Args) > 1 {
		cmd = os.Args[1]
	}
	switch cmd {
	case "diff", "generate":
		if e = build(cmd == "generate"); e != nil {
			log.Fatal(e)
		}
	case "watch":
		watch()
	case "serve":
		if os.Getenv("APIDOC_PORT") == "" {
			os.Setenv("APIDOC_PORT", "9999")
		}
		addr := "127.0.0.1:" + os.Getenv("APIDOC_PORT")
		go watch()
		log.Printf("Apifox 数据源 http://%s/openapi.json", addr)
		server := http.Server{Addr: addr, Handler: handler(), ReadHeaderTimeout: 5 * time.Second}
		log.Fatal(server.ListenAndServe())
	default:
		log.Fatal("用法 apidoc [generate|diff|watch|serve]")
	}
}

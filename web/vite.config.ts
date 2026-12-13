// Vite 配置，负责注册 Vue 插件、路径别名，并把 /api 请求代理到本机 APD 网关。
import { fileURLToPath, URL } from "node:url";
import vue from "@vitejs/plugin-vue";
import { defineConfig } from "vite";

// 网关地址，默认本机 8888，可通过 APD_GATEWAY 环境变量切换到其他联调地址。
const apdGateway = process.env.APD_GATEWAY || "http://127.0.0.1:8888";

export default defineConfig({
  plugins: [vue()],
  resolve: {
    alias: {
      "@": fileURLToPath(new URL("./src", import.meta.url)),
    },
  },
  server: {
    port: 5173,
    proxy: {
      // 保留完整 /api/v1 路径转发到网关，避免浏览器跨域预检。
      "/api": {
        target: apdGateway,
        changeOrigin: true,
      },
    },
  },
});

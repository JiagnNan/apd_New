// 前端入口，注册 Pinia 持久化、路由并挂载根组件。
import { createPinia } from "pinia";
import piniaPluginPersistedstate from "pinia-plugin-persistedstate";
import { createApp } from "vue";
import App from "./App.vue";
import router from "./router";
import { onApdSessionExpired } from "./services/apdSessionRefresh";
import "./styles/main.css";

const app = createApp(App);
const pinia = createPinia();

// 启用 Pinia 持久化插件，用于保存 APD 登录会话。
pinia.use(piniaPluginPersistedstate);
app.use(pinia);
app.use(router);
app.mount("#app");

// 会话失效时统一回到登录页，避免停留在需要登录的页面。
onApdSessionExpired(() => {
  if (router.currentRoute.value.name === "auth") {
    return;
  }

  router.replace({ path: "/auth", query: { mode: "login" } });
});

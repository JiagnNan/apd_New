// 应用路由配置，提供登录注册页、账号概览页与账号安全页。
import { createRouter, createWebHistory } from "vue-router";
import { useApdSessionStore } from "@/stores/apdSession";
import AuthView from "@/views/AuthView.vue";
import HomeView from "@/views/HomeView.vue";
import SecurityView from "@/views/SecurityView.vue";

const router = createRouter({
  history: createWebHistory(),
  routes: [
    {
      path: "/",
      name: "home",
      component: HomeView,
      meta: { requiresAuth: true },
    },
    {
      path: "/security",
      name: "security",
      component: SecurityView,
      meta: { requiresAuth: true },
    },
    {
      path: "/auth",
      name: "auth",
      component: AuthView,
    },
    {
      path: "/:pathMatch(.*)*",
      redirect: "/",
    },
  ],
});

// 需要登录的页面在会话缺失或已到期时跳转登录页。
router.beforeEach((to) => {
  if (!to.meta.requiresAuth) {
    return true;
  }

  const sessionStore = useApdSessionStore();

  // 会话已到截止时间，本地凭证不再可用，清理后重新登录。
  if (sessionStore.isSessionExpired) {
    sessionStore.clearSession();
    return { path: "/auth", query: { mode: "login" } };
  }

  // 没有访问令牌也没有刷新令牌时视为未登录。
  if (!sessionStore.accessToken && !sessionStore.refreshToken) {
    return { path: "/auth", query: { mode: "login" } };
  }

  return true;
});

export default router;

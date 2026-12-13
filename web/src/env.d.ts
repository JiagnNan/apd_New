/// <reference types="vite/client" />

// 声明 Vue 单文件组件的模块类型，供 TypeScript 识别 .vue 导入。
declare module "*.vue" {
  import type { DefineComponent } from "vue";

  const component: DefineComponent;
  export default component;
}

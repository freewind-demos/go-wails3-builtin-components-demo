import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";

// 只保留 React 插件，端口用 Vite 默认值。
export default defineConfig({
  plugins: [react()],
  build: {
    // 不清空 dist：目录里有一个被 git 跟踪的 .gitkeep，
    // 它保证「还没打包前端」时 //go:embed 也能编译通过。
    emptyOutDir: false,
  },
});
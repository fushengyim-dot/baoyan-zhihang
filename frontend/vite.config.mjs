import { defineConfig } from 'vite';

// 演示账号口令在“演示构建”时注入：scripts/build_web_demo.sh 设 VITE_DEMO_ACCOUNTS，
// 这里替换成编译期常量。普通构建（CI、镜像）没有这个变量，产物里就没有明文。
export default defineConfig({
  define: {
    __DEMO_ACCOUNTS__: JSON.stringify(process.env.VITE_DEMO_ACCOUNTS || ''),
  },
});

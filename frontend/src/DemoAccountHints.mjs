import React from 'react';

const h = React.createElement;

// 演示账号提示：只在“演示构建”里出现。
// 口令不进仓库、也不进 CI 产物 —— 构建时由 scripts/build_web_demo.sh 从本机 .env 注入
// 一段 JSON 到 __DEMO_ACCOUNTS__；没注入时组件直接返回 null，页面不留痕迹。
// 这样现场演示能一眼看到账号密码，源码与镜像里却没有明文。
function injectedAccounts() {
  try {
    const raw = typeof __DEMO_ACCOUNTS__ === 'string' ? __DEMO_ACCOUNTS__ : '';
    if (!raw) return [];
    const list = JSON.parse(raw);
    return Array.isArray(list) ? list.filter((item) => item && item.username && item.password) : [];
  } catch {
    return [];
  }
}

export function DemoAccountHints({ accounts }) {
  const list = accounts || injectedAccounts();
  if (!list.length) return null;
  return h('aside', { className: 'demo-account-hints', 'aria-label': '演示账号' },
    h('strong', null, '演示账号（仅用于课程演示）'),
    ...list.map((item) => h('p', { key: item.username },
      `${item.role === 'teacher' ? '教师' : '学生'}：${item.username} / ${item.password}`)),
    h('small', null, '合成演示账号，不涉及真实身份；教师入口用于展示资料、学生情况与助手配置。'));
}

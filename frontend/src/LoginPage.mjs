import React, { useEffect, useState } from 'react';
import { DemoAccountHints } from './DemoAccountHints.mjs';
import { authRequest, goHome, safeNext, takeLoginReason } from './auth.mjs';

const h = React.createElement;

// The one place a session is created. Students and teachers enter through the
// same card; where you land afterwards depends on the role the server returns,
// not on which page you came from.
export function LoginPage() {
  const params = typeof window !== 'undefined' && window.location
    ? new URLSearchParams(window.location.search)
    : new URLSearchParams();
  const next = params.get('next');
  // 改完密码被送回这里时，说清楚为什么。
  const carriedNotice = params.get('reason') === 'password' ? '密码已修改，请重新登录。' : '';
  const [ready, setReady] = useState(false);
  const [mode, setMode] = useState('login');
  const [username, setUsername] = useState('');
  const [password, setPassword] = useState('');
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');
  const [notice, setNotice] = useState(carriedNotice);


  useEffect(() => {
    if (!carriedNotice) {
      const saved = takeLoginReason();
      if (saved) setNotice(saved);
    }
    let active = true;
    (async () => {
      const { status, body } = await authRequest('/api/v1/accounts/me');
      if (!active) return;
      if (status === 200 && body?.code === 'OK' && body.data) {
        goHome(body.data.role, next);
        return;
      }
      setReady(true);
    })();
    return () => {
      active = false;
    };
  }, [next]);

  function switchMode(to) {
    setMode(to);
    setError('');
    setNotice('');
  }

  async function login(event) {
    event.preventDefault();
    if (busy) return;
    if (!username.trim() || !password) {
      setError('请填写账号与密码。');
      return;
    }
    setBusy(true);
    setError('');
    try {
      const { status, body } = await authRequest('/api/v1/sessions', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ username: username.trim(), password }),
      });
      if (status === 200 && body?.code === 'OK') {
        const role = body.data?.role;
        setPassword('');
        goHome(role, next);
        return;
      }
      setError(status === 401 ? '账号或密码不正确。' : status === 400 ? '请填写账号与密码。' : '登录服务暂不可用，请稍后重试。');
    } catch {
      setError('网络异常，请稍后重试。');
    } finally {
      setBusy(false);
    }
  }

  async function register(event) {
    event.preventDefault();
    if (busy) return;
    if (!username.trim() || !password) {
      setError('请填写要注册的账号与密码。');
      return;
    }
    setBusy(true);
    setError('');
    try {
      const { status } = await authRequest('/api/v1/accounts', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ username: username.trim(), password }),
      });
      if (status === 200) {
        setNotice('注册请求已提交。请用刚才的账号密码登录；如账号已存在，直接登录即可。');
        setMode('login');
        return;
      }
      setError(status === 400 ? '账号或密码不符合要求：账号 3-120 位，密码至少 12 位。' : '注册服务暂不可用，请稍后重试。');
    } catch {
      setError('网络异常，请稍后重试。');
    } finally {
      setBusy(false);
    }
  }

  if (!ready) {
    return h('main', { className: 'login-page' }, h('p', { className: 'login-wait', role: 'status' }, '正在检查登录状态…'));
  }

  // 回跳只在同一个工作区内生效：教师不会被送回学生页，学生也不会被送回教师页。
  const landing = next && next.startsWith('/teacher') ? next : '';
  const landingHint = landing
    ? `登录后回到 ${landing}`
    : '学生进入信息检索，教师进入数据后台';

  return h('main', { className: 'login-page' },
    h('section', { className: 'login-card', 'aria-label': mode === 'login' ? '登录' : '注册学生账号' },
      h('p', { className: 'login-kicker' }, 'Campus Claw'),
      h('h1', null, mode === 'login' ? '登录' : '注册学生账号'),
      h('p', { className: 'login-sub' }, mode === 'login'
        ? '学生和教师用同一个入口，登录后自动进入各自的工作区。'
        : '本页只开放学生注册；教师账号由课程统一发放。'),
      h(DemoAccountHints, null),
      h('form', { onSubmit: (e) => void (mode === 'login' ? login(e) : register(e)) },
        h('label', null, '账号', h('input', {
          value: username,
          autoComplete: 'username',
          maxLength: 120,
          required: true,
          disabled: busy,
          onChange: (e) => setUsername(e.target.value),
        })),
        h('label', null, '密码', h('input', {
          type: 'password',
          value: password,
          autoComplete: mode === 'login' ? 'current-password' : 'new-password',
          maxLength: 200,
          required: true,
          disabled: busy,
          onChange: (e) => setPassword(e.target.value),
        })),
        h('button', { type: 'submit', disabled: busy }, busy ? (mode === 'login' ? '正在登录…' : '正在提交…') : (mode === 'login' ? '登录' : '注册')),
      ),
      error && h('p', { className: 'login-error', role: 'alert' }, error),
      notice && h('p', { className: 'login-notice', role: 'status' }, notice),
      mode === 'login'
        ? h('p', { className: 'login-switch' }, '还没有学生账号？', h('button', { type: 'button', onClick: () => switchMode('register') }, '去注册'))
        : h('p', { className: 'login-switch' }, '已有账号？', h('button', { type: 'button', onClick: () => switchMode('login') }, '回去登录')),
      h('p', { className: 'login-note' }, landingHint),
    ),
  );
}

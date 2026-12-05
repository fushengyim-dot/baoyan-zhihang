// Shared authentication helpers.
// Every page used to render its own login form, so signing a teacher out and
// signing a student in left the page sitting inside the teacher workspace with
// a student session behind it. Login now happens on one page only: /login.

export const STUDENT_HOME = '/information';
export const TEACHER_HOME = '/teacher-dashboard';

export function roleHome(role) {
  return role === 'teacher' ? TEACHER_HOME : STUDENT_HOME;
}

// Only same-site absolute paths are honoured, and the two workspaces never
// cross: a student is not sent back into the teacher area, and a teacher is not
// dropped into a student page just because that was the last page open (for
// example right after signing out of the student workspace).
export function safeNext(next, role) {
  if (typeof next !== 'string') return null;
  if (!next.startsWith('/') || next.startsWith('//') || next.startsWith('/login')) return null;
  const teacherPath = next.startsWith('/teacher');
  if (role === 'teacher') return teacherPath ? next : null;
  return teacherPath ? null : next;
}

function currentPath() {
  if (typeof window === 'undefined' || !window.location) return '/';
  return window.location.pathname + window.location.search;
}

function leave(target) {
  if (typeof window === 'undefined' || !window.location || typeof window.location.replace !== 'function') return false;
  window.location.replace(target);
  return true;
}

export function loginURL(next) {
  return '/login?next=' + encodeURIComponent(next === undefined ? currentPath() : next);
}

export function goLogin(next) {
  return leave(loginURL(next));
}

const REASON_KEY = 'baoyan.login.reason';

// 页面跳登录时有两条路在跑（业务动作和 GoLogin 组件），用 sessionStorage
// 传一句话，避免两边各 replace 一次、后一次把前一次的 query 冲掉。
export function markLoginReason(reason) {
  try {
    if (typeof sessionStorage !== 'undefined') sessionStorage.setItem(REASON_KEY, reason);
  } catch {}
}

export function takeLoginReason() {
  try {
    if (typeof sessionStorage === 'undefined') return '';
    const saved = sessionStorage.getItem(REASON_KEY) ?? '';
    sessionStorage.removeItem(REASON_KEY);
    return saved === 'password' ? '密码已修改，请重新登录。' : '';
  } catch {
    return '';
  }
}

// Leave for /login carrying a reason we want shown on the card, and the page
// the person was on so they can come back after signing in again.
export function goLoginReason(reason) {
  const next = typeof window !== 'undefined' && window.location ? window.location.pathname + window.location.search : '/';
  return leave('/login?reason=' + encodeURIComponent(reason) + '&next=' + encodeURIComponent(next));
}

export function goHome(role, next) {
  return leave(safeNext(next, role) || roleHome(role));
}

export async function authRequest(path, options = {}) {
  const response = await fetch(path, { credentials: 'same-origin', ...options });
  const body = await response.json().catch(() => null);
  return { status: response.status, body };
}

export async function readAccount() {
  const { status, body } = await authRequest('/api/v1/accounts/me');
  if (status === 200 && body?.code === 'OK') return body.data ?? null;
  return null;
}

export async function signOutAndLeave() {
  try {
    await authRequest('/api/v1/sessions/current', { method: 'DELETE' });
  } catch {
    // The cookie is cleared by the server; if the call failed we still leave
    // the page rather than keep showing a workspace we cannot prove we left.
  }
  leave('/login');
}

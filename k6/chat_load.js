import http from 'k6/http';
import { check, sleep } from 'k6';

// 同参对比用脚本：登录 + 建会话（学生角色的主链路）。
// 检索压测见 scripts/bench_search.mjs —— A 批权限收紧后 /api/v1/knowledge/search 只对教师开放，
// 学生会话仍可用，所以本脚本压“登录 → 建会话”，检索口径以 bench_search.mjs 的两轮数字为准。
export const options = {
  scenarios: {
    chat: { executor: 'constant-vus', vus: 20, duration: '20s' },
  },
  thresholds: { http_req_duration: ['p(95)<800'], http_req_failed: ['rate<0.01'] },
};

const BASE = __ENV.BASE_URL || 'http://127.0.0.1:18770';
// 账号口令只从环境变量读：K6_USERNAME / K6_PASSWORD（本机 .env 注入），仓库不留明文。
const USER = __ENV.K6_USERNAME || '';
const PASS = __ENV.K6_PASSWORD || '';
if (!USER || !PASS) throw new Error('缺少 K6_USERNAME / K6_PASSWORD：请从本机 .env 注入后再跑');

export default function () {
  const login = http.post(`${BASE}/api/v1/sessions`, JSON.stringify({ username: USER, password: PASS }), { headers: { 'Content-Type': 'application/json' } });
  check(login, { 'login 200': (r) => r.status === 200 });
  const session = http.post(`${BASE}/api/v1/chat/sessions`, JSON.stringify({ title: '压测会话' }), {
    headers: { 'Content-Type': 'application/json' },
    cookies: login.cookies,
  });
  check(session, { 'session 201': (r) => r.status === 201 });
  sleep(0.05);
}

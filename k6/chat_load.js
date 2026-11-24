import http from 'k6/http';
import { check, sleep } from 'k6';

// 同参对比用脚本：知识检索（关键词模式）为主路径，登录后复用 Cookie。
export const options = {
  scenarios: {
    search: { executor: 'constant-vus', vus: 20, duration: '20s' },
  },
  thresholds: { http_req_duration: ['p(95)<80'], http_req_failed: ['rate<0.01'] },
};

const BASE = __ENV.BASE_URL || 'http://127.0.0.1:18770';

export default function () {
  const login = http.post(`${BASE}/api/v1/sessions`, JSON.stringify({ username: 'student_a1', password: 'ClassDemo#2026!' }), { headers: { 'Content-Type': 'application/json' } });
  check(login, { 'login 200': (r) => r.status === 200 });
  const res = http.post(`${BASE}/api/v1/knowledge/search`, JSON.stringify({ query: '学院什么时候组织线上面试', mode: 'keyword' }), { headers: { 'Content-Type': 'application/json' } });
  check(res, { 'search 200': (r) => r.status === 200 });
  sleep(0.05);
}

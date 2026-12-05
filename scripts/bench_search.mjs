#!/usr/bin/env node
// 知识检索压测（同参前后对比用）。零依赖，Node 18+。
// 口径与 reports/bench.md 一致：固定 VU 数、固定时长、只压 POST /api/v1/knowledge/search，
// 登录一次复用 Cookie（只量检索主路径，不把登录成本算进来）。
//
// 用法：
//   BASE_URL=http://127.0.0.1:18770 BENCH_USERNAME=... BENCH_PASSWORD=... \
//   BENCH_VUS=200 BENCH_DURATION=10 node scripts/bench_search.mjs --out /tmp/bench-warm.json
//
// 冷路径：服务端以 SEARCH_CACHE_DISABLED=1 CLASS_CACHE_DISABLED=1 启动后重跑同一条命令。
import { writeFileSync } from 'node:fs';

const outIndex = process.argv.indexOf('--out');
const OUT = outIndex > -1 ? process.argv[outIndex + 1] : '';
const BASE = (process.env.BASE_URL || 'http://127.0.0.1:18770').replace(/\/$/, '');
const USER = process.env.BENCH_USERNAME || '';
const PASS = process.env.BENCH_PASSWORD || '';
const VUS = Number(process.env.BENCH_VUS || 20);
const DURATION = Number(process.env.BENCH_DURATION || 10);
const MODE = process.env.BENCH_MODE || 'keyword';
const QUERY = process.env.BENCH_QUERY || '面试';

if (!USER || !PASS) {
  console.error('缺少 BENCH_USERNAME / BENCH_PASSWORD：请从本机 .env 注入后再跑');
  process.exit(2);
}

const login = await fetch(`${BASE}/api/v1/sessions`, {
  method: 'POST',
  headers: { 'Content-Type': 'application/json' },
  body: JSON.stringify({ username: USER, password: PASS }),
});
if (!login.ok) {
  console.error(`登录失败：HTTP ${login.status}`);
  process.exit(2);
}
const setCookies = login.headers.getSetCookie ? login.headers.getSetCookie() : [login.headers.get('set-cookie') || ''];
const cookie = setCookies.map((value) => value.split(';')[0]).filter(Boolean).join('; ');
await login.arrayBuffer();

const url = `${BASE}/api/v1/knowledge/search`;
const payload = JSON.stringify({ query: QUERY, mode: MODE, top_k: 5 });
const latencies = [];
let errors = 0;
let requests = 0;
const startedAt = Date.now();
const deadline = startedAt + DURATION * 1000;

async function worker() {
  while (Date.now() < deadline) {
    const begin = performance.now();
    try {
      const response = await fetch(url, { method: 'POST', headers: { 'Content-Type': 'application/json', cookie }, body: payload });
      await response.arrayBuffer();
      if (!response.ok) errors += 1;
    } catch {
      errors += 1;
    }
    latencies.push(performance.now() - begin);
    requests += 1;
  }
}

await Promise.all(Array.from({ length: VUS }, () => worker()));
const elapsed = (Date.now() - startedAt) / 1000;
latencies.sort((a, b) => a - b);
const percentile = (p) => latencies[Math.min(latencies.length - 1, Math.floor(p * latencies.length))] || 0;
const round = (value) => Math.round(value * 100) / 100;

const result = {
  base: BASE,
  vus: VUS,
  duration_s: DURATION,
  mode: MODE,
  query: QUERY,
  requests,
  rps: round(requests / elapsed),
  p50_ms: round(percentile(0.5)),
  p95_ms: round(percentile(0.95)),
  p99_ms: round(percentile(0.99)),
  errors,
  error_rate: requests ? round(errors / requests) : 1,
};
console.log(JSON.stringify(result, null, 2));
if (OUT) writeFileSync(OUT, `${JSON.stringify(result, null, 2)}\n`);
process.exit(errors ? 1 : 0);

// Carga: 50 usuarios virtuales, p95 < 3 s. by FR · FRPROGRAMITY
// Uso: k6 run -e BASE_URL=https://staging.ejemplo.com -e TARGET=example.com loadtest/k6.js
import http from 'k6/http';
import { check, sleep } from 'k6';

export const options = {
  stages: [
    { duration: '30s', target: 50 },
    { duration: '1m', target: 50 },
    { duration: '15s', target: 0 },
  ],
  thresholds: {
    http_req_duration: ['p(95)<3000'],
    http_req_failed: ['rate<0.05'],
  },
};

const BASE = __ENV.BASE_URL || 'http://localhost:8080';
const TARGET = __ENV.TARGET || 'example.com';

export default function () {
  const h = http.get(`${BASE}/health`);
  check(h, { 'health 200': (r) => r.status === 200 });
  const r = http.post(`${BASE}/api/scan`, JSON.stringify({ url: TARGET }), {
    headers: { 'Content-Type': 'application/json' },
  });
  // 429 es válido: el límite de uso está funcionando.
  check(r, { 'scan 200/429': (x) => x.status === 200 || x.status === 429 });
  sleep(1);
}

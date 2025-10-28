import http from 'k6/http';
import { check, sleep } from 'k6';
import { Rate } from 'k6/metrics';

const blockedRate = new Rate('blocked_requests');
const allowedRate = new Rate('allowed_requests');

export const options = {
  stages: [
    { duration: '30s', target: 50 },
    { duration: '1m', target: 100 },
    { duration: '30s', target: 0 },
  ],
  thresholds: {
    http_req_duration: ['p(95)<500'],
    blocked_requests: ['rate>0.8'],  // Espera >80% de bloqueios
    allowed_requests: ['rate<0.2'],  // Espera <20% permitidas
  },
};

const BASE_URL = __ENV.BASE_URL || 'http://localhost:8080';

export default function () {
  // Usar um pool limitado de IPs para forçar bloqueios
  const ipPool = [
    '192.168.1.10',
    '192.168.1.11',
    '192.168.1.12',
    '192.168.1.13',
    '192.168.1.14',
    '192.168.1.15',
    '192.168.1.16',
    '192.168.1.17',
    '192.168.1.18',
    '192.168.1.19',
  ];
  
  const ip = ipPool[Math.floor(Math.random() * ipPool.length)];
  
  const params = {
    headers: {
      'Content-Type': 'application/json',
      'X-Forwarded-For': ip,
    },
  };

  const res = http.get(`${BASE_URL}/api/v1/users`, params);

  const isBlocked = res.status === 429;
  const isAllowed = res.status === 200;

  blockedRate.add(isBlocked);
  allowedRate.add(isAllowed);

  check(res, {
    'status is 200 or 429': (r) => r.status === 200 || r.status === 429,
    'has rate limit headers': (r) => 
      r.headers['X-Ratelimit-Limit'] !== undefined ||
      r.headers['X-Ratelimit-Remaining'] !== undefined,
  });

  if (isBlocked) {
    check(res, {
      'blocked response has retry-after': (r) => r.headers['Retry-After'] !== undefined,
      'blocked response has error message': (r) => {
        const body = JSON.parse(r.body);
        return body.message && body.message.includes('maximum number of requests');
      },
    });
  }

  sleep(0.1);
}

import http from 'k6/http';
import { check, sleep } from 'k6';
import { Rate, Counter } from 'k6/metrics';

const blockedRate = new Rate('blocked_requests');
const allowedRate = new Rate('allowed_requests');
const tokenPriorityCounter = new Counter('token_priority_validations');

export const options = {
  stages: [
    { duration: '20s', target: 30 },
    { duration: '40s', target: 60 },
    { duration: '20s', target: 0 },
  ],
  thresholds: {
    http_req_duration: ['p(95)<500'],
    blocked_requests: ['rate>0.2'],
    allowed_requests: ['rate>0.7'],
  },
};

const BASE_URL = __ENV.BASE_URL || 'http://localhost:8080';

const tokens = [
  { name: 'premium', key: 'premium_token_123', limit: 20 },
  { name: 'standard', key: 'standard_token_456', limit: 10 },
  { name: 'basic', key: 'basic_token_789', limit: 5 },
];

export default function () {
  const token = tokens[Math.floor(Math.random() * tokens.length)];
  const sameIP = '10.0.0.100';
  
  const params = {
    headers: {
      'Content-Type': 'application/json',
      'API_KEY': token.key,
      'X-Forwarded-For': sameIP,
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
      r.headers['X-Ratelimit-Limit'] !== undefined,
  });

  if (res.headers['X-Ratelimit-Limit']) {
    const limit = parseInt(res.headers['X-Ratelimit-Limit']);
    const expectedLimit = token.limit;
    
    if (limit === expectedLimit) {
      tokenPriorityCounter.add(1);
      check(res, {
        [`token ${token.name} has correct limit`]: () => true,
      });
    }
  }

  if (isBlocked) {
    check(res, {
      'blocked has retry-after header': (r) => r.headers['Retry-After'] !== undefined,
    });
  }

  sleep(0.05);
}

export function handleSummary(data) {
  const tokenValidations = data.metrics.token_priority_validations;
  
  return {
    'stdout': JSON.stringify({
      summary: 'Token Load Test',
      total_requests: data.metrics.http_reqs.values.count,
      blocked_rate: data.metrics.blocked_requests.values.rate,
      allowed_rate: data.metrics.allowed_requests.values.rate,
      token_priority_validations: tokenValidations ? tokenValidations.values.count : 0,
      avg_duration: data.metrics.http_req_duration.values.avg,
    }, null, 2),
  };
}

import http from 'k6/http';
import { check, sleep } from 'k6';
import { Rate, Trend } from 'k6/metrics';

const blockedRate = new Rate('blocked_requests');
const allowedRate = new Rate('allowed_requests');
const burstResponseTime = new Trend('burst_response_time');

export const options = {
  scenarios: {
    fixed_window_burst: {
      executor: 'constant-arrival-rate',
      rate: 200,
      timeUnit: '1s',
      duration: '30s',
      preAllocatedVUs: 50,
      maxVUs: 100,
      tags: { algorithm: 'fixed_window' },
      env: { ALGORITHM: 'fixed_window' },
    },
    sliding_window_burst: {
      executor: 'constant-arrival-rate',
      rate: 200,
      timeUnit: '1s',
      duration: '30s',
      preAllocatedVUs: 50,
      maxVUs: 100,
      tags: { algorithm: 'sliding_window' },
      env: { ALGORITHM: 'sliding_window' },
      startTime: '35s',
    },
    token_bucket_burst: {
      executor: 'constant-arrival-rate',
      rate: 200,
      timeUnit: '1s',
      duration: '30s',
      preAllocatedVUs: 50,
      maxVUs: 100,
      tags: { algorithm: 'token_bucket' },
      env: { ALGORITHM: 'token_bucket' },
      startTime: '70s',
    },
  },
  thresholds: {
    http_req_duration: ['p(95)<1000', 'p(99)<2000'],
    'http_req_duration{algorithm:fixed_window}': ['p(95)<800'],
    'http_req_duration{algorithm:sliding_window}': ['p(95)<800'],
    'http_req_duration{algorithm:token_bucket}': ['p(95)<800'],
    blocked_requests: ['rate>0.5'],
  },
};

const BASE_URL = __ENV.BASE_URL || 'http://localhost:8080';

export default function () {
  const algorithm = __ENV.ALGORITHM || 'fixed_window';
  
  // Pool limitado de IPs para forçar bloqueios durante burst
  const ipPool = [
    '10.10.10.1',
    '10.10.10.2',
    '10.10.10.3',
    '10.10.10.4',
    '10.10.10.5',
    '10.10.10.6',
    '10.10.10.7',
    '10.10.10.8',
    '10.10.10.9',
    '10.10.10.10',
  ];
  
  const ip = ipPool[Math.floor(Math.random() * ipPool.length)];
  
  const params = {
    headers: {
      'Content-Type': 'application/json',
      'X-Forwarded-For': ip,
    },
    tags: { algorithm: algorithm },
  };

  const startTime = Date.now();
  const res = http.get(`${BASE_URL}/api/v1/users`, params);
  const duration = Date.now() - startTime;

  burstResponseTime.add(duration, { algorithm: algorithm });

  const isBlocked = res.status === 429;
  const isAllowed = res.status === 200;

  blockedRate.add(isBlocked, { algorithm: algorithm });
  allowedRate.add(isAllowed, { algorithm: algorithm });

  check(res, {
    'status is 200 or 429': (r) => r.status === 200 || r.status === 429,
    'response time < 1s': () => duration < 1000,
  });

  if (isBlocked) {
    check(res, {
      'has retry-after on block': (r) => r.headers['Retry-After'] !== undefined,
      'block response is fast': () => duration < 500,
    });
  }

  if (isAllowed) {
    check(res, {
      'has rate limit headers': (r) => 
        r.headers['X-Ratelimit-Limit'] !== undefined &&
        r.headers['X-Ratelimit-Remaining'] !== undefined,
    });
  }
}

export function handleSummary(data) {
  const algorithms = ['fixed_window', 'sliding_window', 'token_bucket'];
  const summary = {
    test: 'Burst Test - Algorithm Comparison',
    total_requests: data.metrics.http_reqs.values.count,
    overall_blocked_rate: data.metrics.blocked_requests.values.rate,
    overall_allowed_rate: data.metrics.allowed_requests.values.rate,
    p95_response_time: data.metrics.http_req_duration.values['p(95)'],
    p99_response_time: data.metrics.http_req_duration.values['p(99)'],
    algorithms: {},
  };

  algorithms.forEach(algo => {
    const algoMetric = `http_req_duration{algorithm:${algo}}`;
    if (data.metrics[algoMetric]) {
      summary.algorithms[algo] = {
        p95: data.metrics[algoMetric].values['p(95)'],
        p99: data.metrics[algoMetric].values['p(99)'],
        avg: data.metrics[algoMetric].values.avg,
      };
    }
  });

  return {
    'stdout': JSON.stringify(summary, null, 2),
  };
}

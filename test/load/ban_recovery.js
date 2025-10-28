import http from 'k6/http';
import { check, sleep } from 'k6';
import { Counter, Gauge } from 'k6/metrics';

const bannedCounter = new Counter('banned_count');
const recoveredCounter = new Counter('recovered_count');
const currentlyBanned = new Gauge('currently_banned');

export const options = {
  scenarios: {
    ban_and_recover: {
      executor: 'per-vu-iterations',
      vus: 10,
      iterations: 1,
      maxDuration: '5m',
    },
  },
  thresholds: {
    banned_count: ['count>0'],
    recovered_count: ['count>0'],
  },
};

const BASE_URL = __ENV.BASE_URL || 'http://localhost:8080';
const BLOCK_DURATION = parseInt(__ENV.BLOCK_DURATION || '10');

export default function () {
  const vuId = __VU;
  const ip = `192.168.100.${vuId}`;
  
  console.log(`[VU ${vuId}] Starting ban and recovery test for IP ${ip}`);

  const params = {
    headers: {
      'Content-Type': 'application/json',
      'X-Forwarded-For': ip,
    },
  };

  let requestCount = 0;
  let isBanned = false;
  let banTime = null;

  console.log(`[VU ${vuId}] Phase 1: Sending requests until banned...`);
  
  while (!isBanned && requestCount < 50) {
    const res = http.get(`${BASE_URL}/api/v1/users`, params);
    requestCount++;

    if (res.status === 429) {
      isBanned = true;
      banTime = Date.now();
      bannedCounter.add(1);
      currentlyBanned.add(1);
      
      const retryAfter = res.headers['Retry-After'];
      console.log(`[VU ${vuId}] BANNED after ${requestCount} requests. Retry-After: ${retryAfter}s`);
      
      check(res, {
        'got banned (429)': () => true,
        'has retry-after header': (r) => r.headers['Retry-After'] !== undefined,
        'has error message': (r) => {
          try {
            const body = JSON.parse(r.body);
            return body.message && body.message.includes('maximum number of requests');
          } catch (e) {
            return false;
          }
        },
      });
    } else {
      check(res, {
        'request allowed before ban': (r) => r.status === 200,
      });
    }

    sleep(0.1);
  }

  if (!isBanned) {
    console.log(`[VU ${vuId}] WARNING: Did not get banned after ${requestCount} requests`);
    return;
  }

  console.log(`[VU ${vuId}] Phase 2: Verifying ban is active...`);
  
  for (let i = 0; i < 3; i++) {
    const res = http.get(`${BASE_URL}/api/v1/users`, params);
    
    check(res, {
      'still banned during ban period': (r) => r.status === 429,
    });
    
    sleep(1);
  }

  const waitTime = BLOCK_DURATION + 2;
  console.log(`[VU ${vuId}] Phase 3: Waiting ${waitTime}s for ban to expire...`);
  sleep(waitTime);

  console.log(`[VU ${vuId}] Phase 4: Testing recovery after ban expiration...`);
  
  const recoveryRes = http.get(`${BASE_URL}/api/v1/users`, params);
  
  const recovered = recoveryRes.status === 200;
  
  if (recovered) {
    recoveredCounter.add(1);
    currentlyBanned.add(-1);
    console.log(`[VU ${vuId}] RECOVERED: Successfully made request after ban expiration`);
  } else {
    console.log(`[VU ${vuId}] FAILED TO RECOVER: Status ${recoveryRes.status}`);
  }

  check(recoveryRes, {
    'recovered after ban expiration': (r) => r.status === 200,
    'has rate limit headers after recovery': (r) => 
      r.headers['X-Ratelimit-Limit'] !== undefined,
  });

  console.log(`[VU ${vuId}] Phase 5: Verifying normal operation after recovery...`);
  
  for (let i = 0; i < 5; i++) {
    const res = http.get(`${BASE_URL}/api/v1/users`, params);
    
    check(res, {
      'requests work normally after recovery': (r) => r.status === 200 || r.status === 429,
    });
    
    sleep(0.5);
  }

  const totalTime = (Date.now() - banTime) / 1000;
  console.log(`[VU ${vuId}] Test completed. Total time from ban to recovery: ${totalTime.toFixed(2)}s`);
}

export function handleSummary(data) {
  const summary = {
    test: 'Ban and Recovery Test',
    block_duration_config: BLOCK_DURATION,
    total_vus: data.root_group.checks ? Object.keys(data.root_group.checks).length : 0,
    banned_count: data.metrics.banned_count ? data.metrics.banned_count.values.count : 0,
    recovered_count: data.metrics.recovered_count ? data.metrics.recovered_count.values.count : 0,
    success_rate: 0,
  };

  if (summary.banned_count > 0) {
    summary.success_rate = (summary.recovered_count / summary.banned_count * 100).toFixed(2) + '%';
  }

  return {
    'stdout': JSON.stringify(summary, null, 2),
  };
}

import http from 'k6/http';
import { check, sleep } from 'k6';
import { Rate } from 'k6/metrics';

// Custom metrics
const errorRate = new Rate('error_rate');

export const options = {
    stages: [
        { duration: '10s', target: 50 },  // Ramp up to 50 VUs over 10 seconds
        { duration: '50s', target: 10 },  // Stay at 10 VUs for 50 seconds
        { duration: '10s', target: 0 },   // Ramp down to 0 VUs over 10 seconds
    ],
    thresholds: {
        http_req_duration: ['p(95)<100'], // 95% of requests should be below 100ms
        http_req_failed: ['rate<0.01'],   // Error rate should be less than 1% (effectively 0%)
        error_rate: ['rate<0.01'],        // Custom error rate threshold
    },
};

export default function () {
    const url = 'http://localhost:8080/api/hello';

    const params = {
        headers: {
            'Authorization': 'eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHBpcmVkIjoxNzU3NDc5NDc3ODA2LCJpZCI6IiIsInVzZXJuYW1lIjoiam9rbyJ9.L8cPDHbd1OQmPbMlYcHch1PjxYw2Y2x-EucjCy7kLlA',
            'Content-Type': 'application/json',
        },
    };

    const response = http.get(url, params);

    // Check response status and response time
    const isSuccess = check(response, {
        'status is 200': (r) => r.status === 200,
        'response time < 100ms': (r) => r.timings.duration < 100,
        'response body exists': (r) => r.body && r.body.length > 0,
    });

    // Track error rate
    errorRate.add(!isSuccess);

    // Optional: Add a small sleep to simulate real user behavior
    // sleep(0.1); // 100ms sleep between requests
}
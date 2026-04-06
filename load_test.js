import http from 'k6/http';
import { check } from 'k6';

const WALLET_ID = '550e8400-e29b-41d4-a716-446655440000';

export const options = {
    scenarios: {
        high_load: {
            executor: 'constant-arrival-rate',
            rate: 1000,
            timeUnit: '1s',
            duration: '30s',
            preAllocatedVUs: 100,
            maxVUs: 1000,
        },
    },
};

export default function () {
    const res = http.post('http://localhost:8080/api/v1/wallet',
        JSON.stringify({
            valletId: WALLET_ID,
            operationType: 'DEPOSIT',
            amount: 1,
        }),
        { headers: { 'Content-Type': 'application/json' } }
    );

    check(res, {
        'status is 200': (r) => r.status === 200,
        'no 5xx errors': (r) => r.status < 500,
    });
}
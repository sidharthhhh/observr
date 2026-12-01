const test = require('node:test');
const assert = require('node:assert/strict');
const http = require('node:http');
const { ObserverClient } = require('../dist/index.js');
const { RouteNormalizer } = require('../dist/normalizer.js');
const { EventBuffer } = require('../dist/buffer.js');
const { validateConfig } = require('../dist/config.js');

test('RouteNormalizer normalizes IDs, UUIDs, emails, and query strings', () => {
    const normalizer = new RouteNormalizer();
    assert.equal(normalizer.normalize('/users/12345?foo=bar'), '/users/:id');
    assert.equal(
        normalizer.normalize('/orders/550e8400-e29b-41d4-a716-446655440000'),
        '/orders/:id'
    );
    assert.equal(normalizer.normalize('/accounts/test@example.com#sec'), '/accounts/:email');
    assert.equal(normalizer.normalize('health/'), '/health');
});

test('EventBuffer enforces maxSize by dropping oldest events', () => {
    const buffer = new EventBuffer(2);
    const mk = (route) => ({
        service: 'svc',
        environment: 'test',
        timestamp: 1,
        latency_ms: 1,
        http: { method: 'GET', route, status_code: 200 },
        error: { is_error: false },
    });

    buffer.add(mk('/1'));
    buffer.add(mk('/2'));
    buffer.add(mk('/3'));

    assert.equal(buffer.length, 2);
    const flushed = buffer.flush();
    assert.deepEqual(
        flushed.map((e) => e.http.route),
        ['/2', '/3']
    );
    assert.equal(buffer.length, 0);
});

test('validateConfig rejects missing required fields', () => {
    assert.throws(() => validateConfig({ ingestUrl: '', apiKey: 'k', serviceName: 's', environment: 'e' }));
});

test('ObserverClient sends normalized events to /api/v1/ingest', async () => {
    const received = [];
    const server = http.createServer((req, res) => {
        let body = '';
        req.on('data', (chunk) => { body += chunk; });
        req.on('end', () => {
            received.push({
                url: req.url,
                apiKey: req.headers['x-observer-api-key'],
                payload: JSON.parse(body),
            });
            res.writeHead(202, { 'Content-Type': 'application/json' });
            res.end('{"success":true}');
        });
    });

    await new Promise((resolve) => server.listen(0, '127.0.0.1', resolve));
    const port = server.address().port;

    const client = new ObserverClient({
        ingestUrl: `http://127.0.0.1:${port}`,
        apiKey: 'obs_node_test',
        serviceName: 'node-svc',
        environment: 'test',
        flushIntervalMs: 60000,
    });

    client.track('get', '/users/999', 200, 12.5);
    await client.flush();
    await client.close();
    server.close();

    assert.equal(received.length, 1);
    assert.equal(received[0].url, '/api/v1/ingest');
    assert.equal(received[0].apiKey, 'obs_node_test');
    assert.equal(received[0].payload.http.route, '/users/:id');
    assert.equal(received[0].payload.http.method, 'GET');
});

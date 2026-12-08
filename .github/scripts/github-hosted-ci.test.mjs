import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';

const source = readFileSync(new URL('../workflows/ci.yml', import.meta.url), 'utf8');

test('every CI job uses a standard GitHub-hosted Ubuntu VM', () => {
    const runners = [...source.matchAll(/^\s+runs-on:\s*(.+)$/gm)].map((match) => match[1]);
    assert.deepEqual(runners, ['ubuntu-latest']);
    assert.doesNotMatch(source, /self-hosted|ditrois-ci-ovh|ditrois-deploy-ovh|pull_request_target/);
});

test('runner migration retains application checks and read-only checkout', () => {
    assert.match(source, /permissions:\n    contents: read/);
    assert.match(source, /persist-credentials: false/);
    for (const command of [
        'npm ci',
        'npm run types:check',
        'npm run check',
        'npm run build',
        'go test -race ./...',
        'go vet ./...',
        'go build -o app .',
    ]) {
        assert.ok(source.includes(command), command);
    }
});

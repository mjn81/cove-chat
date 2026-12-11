import { test } from 'node:test';
import assert from 'node:assert/strict';
import { decide, isUnassignedCancel } from './retry-unassigned.mjs';

// Shapes follow GET /repos/{repo}/actions/runs/{id}/attempts/{n}/jobs (only the fields the rule reads).
const noRunnerCancel = { name: 'desktop', status: 'completed', conclusion: 'cancelled', runner_id: 0, runner_name: '', steps: [] };
const nullRunnerCancel = { name: 'desktop (macos-latest)', status: 'completed', conclusion: 'cancelled', runner_id: null, runner_name: null, steps: [] };
const ranThenCancelled = { name: 'web', status: 'completed', conclusion: 'cancelled', runner_id: 12, runner_name: 'GitHub Actions 12', steps: [{}] };
const ok = { name: 'backend', status: 'completed', conclusion: 'success', runner_id: 9, runner_name: 'GitHub Actions 9' };
const failed = { name: 'web', status: 'completed', conclusion: 'failure', runner_id: 9, runner_name: 'GitHub Actions 9' };

const SHA = 'a'.repeat(40);
const run = (attempt = 1) => ({ run_attempt: attempt, head_sha: SHA });

test('no-runner cancel on the latest sha is retried', () => {
  const d = decide({ run: run(), jobs: [ok, noRunnerCancel], latestSha: SHA, isRelease: false });
  assert.equal(d.retry, true);
  assert.deepEqual(d.jobs, ['desktop']);
});

test('null runner fields count as unassigned', () => {
  assert.equal(isUnassignedCancel(nullRunnerCancel), true);
  assert.equal(decide({ run: run(2), jobs: [nullRunnerCancel], latestSha: SHA, isRelease: false }).retry, true);
});

test('concurrency cancel on an outdated sha is not retried', () => {
  const d = decide({ run: run(), jobs: [noRunnerCancel], latestSha: 'b'.repeat(40), isRelease: false });
  assert.equal(d.retry, false);
  assert.match(d.reason, /no longer the latest/);
});

test('a job that ran and was then cancelled is not retried', () => {
  assert.equal(decide({ run: run(), jobs: [ranThenCancelled], latestSha: SHA, isRelease: false }).retry, false);
});

test('attempt 3 is not retried', () => {
  const d = decide({ run: run(3), jobs: [noRunnerCancel], latestSha: SHA, isRelease: false });
  assert.equal(d.retry, false);
  assert.match(d.reason, /limit/);
});

test('release runs ignore the latest-sha rule', () => {
  assert.equal(decide({ run: run(), jobs: [noRunnerCancel], latestSha: null, isRelease: true }).retry, true);
});

test('success and plain failures do nothing', () => {
  assert.equal(decide({ run: run(), jobs: [ok, ok], latestSha: SHA, isRelease: false }).retry, false);
  assert.equal(decide({ run: run(), jobs: [ok, failed], latestSha: SHA, isRelease: false }).retry, false);
});

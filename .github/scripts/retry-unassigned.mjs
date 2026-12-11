// Decides whether a finished workflow run should be re-run because GitHub never assigned a runner to one of its
// jobs, and (when run directly) does the re-run through the REST API. No repository code is checked out or run.
//
// The decision (`decide`) is a pure function so it can be tested with recorded job JSON; see retry-unassigned.test.mjs.

export const MAX_ATTEMPTS = 3;

/** A job that was cancelled without ever getting a runner: GitHub's "no Mac available" case. */
export function isUnassignedCancel(job) {
  if (job.conclusion !== 'cancelled') return false;
  const noName = job.runner_name == null || job.runner_name === '';
  const noId = job.runner_id == null || job.runner_id === 0;
  return noName || noId;
}

const short = (sha) => (sha ? String(sha).slice(0, 7) : 'unknown');

/**
 * @param {{run: {run_attempt: number, head_sha: string}, jobs: object[], latestSha: string|null, isRelease: boolean}} input
 * @returns {{retry: boolean, reason: string, jobs: string[]}}
 */
export function decide({ run, jobs, latestSha, isRelease }) {
  const stuck = jobs.filter(isUnassignedCancel).map((j) => j.name);
  if (stuck.length === 0) return { retry: false, reason: 'no job was cancelled without a runner', jobs: [] };
  if (run.run_attempt >= MAX_ATTEMPTS) {
    return { retry: false, reason: `attempt ${run.run_attempt} is already the limit (${MAX_ATTEMPTS})`, jobs: stuck };
  }
  if (!isRelease && latestSha !== run.head_sha) {
    return {
      retry: false,
      reason: `head ${short(run.head_sha)} is no longer the latest (${short(latestSha)}), so this was a normal concurrency cancel`,
      jobs: stuck,
    };
  }
  return {
    retry: true,
    reason: `no runner was ever assigned${isRelease ? ' (release run)' : ' and the head commit is still the latest'}`,
    jobs: stuck,
  };
}

// ---- API side ---------------------------------------------------------------------------------------------------

async function api(path, { method = 'GET' } = {}) {
  const res = await fetch(`${process.env.GITHUB_API_URL || 'https://api.github.com'}${path}`, {
    method,
    headers: {
      Authorization: `Bearer ${process.env.GITHUB_TOKEN}`,
      Accept: 'application/vnd.github+json',
      'X-GitHub-Api-Version': '2022-11-28',
    },
  });
  if (!res.ok) throw new Error(`${method} ${path} -> ${res.status} ${await res.text()}`);
  return res.status === 204 ? null : res.json();
}

async function listJobs(repo, runId, attempt) {
  const out = [];
  for (let page = 1; ; page++) {
    const r = await api(`/repos/${repo}/actions/runs/${runId}/attempts/${attempt}/jobs?per_page=100&page=${page}`);
    out.push(...r.jobs);
    if (r.jobs.length < 100) return out;
  }
}

/** The newest head commit of the run's PR or branch, or null when it cannot be told. */
async function latestShaFor(repo, run) {
  if (run.event === 'pull_request') {
    const pr = run.pull_requests?.[0];
    if (pr) return (await api(`/repos/${repo}/pulls/${pr.number}`)).head.sha;
    // Fork PRs carry no pull_requests entry: fall back to the newest run of the same workflow and branch.
    const q = new URLSearchParams({ branch: run.head_branch, event: 'pull_request', per_page: '1' });
    const r = await api(`/repos/${repo}/actions/workflows/${run.workflow_id}/runs?${q}`);
    return r.workflow_runs[0]?.head_sha ?? null;
  }
  return (await api(`/repos/${repo}/branches/${encodeURIComponent(run.head_branch)}`)).commit.sha;
}

async function main() {
  const repo = process.env.GITHUB_REPOSITORY;
  const run = JSON.parse(process.env.RUN_JSON);
  if (run.conclusion !== 'cancelled') {
    console.log(`Run ${run.id} (${run.name}) ended ${run.conclusion}; nothing to retry.`);
    return;
  }
  const jobs = await listJobs(repo, run.id, run.run_attempt);
  const isRelease = run.name === 'Release';
  const latestSha = isRelease ? null : await latestShaFor(repo, run);
  const d = decide({ run, jobs, latestSha, isRelease });
  const label = `run ${run.id} (${run.name}, attempt ${run.run_attempt})`;
  if (!d.retry) {
    console.log(`Not retrying ${label}: ${d.reason}.${d.jobs.length ? ` Runner-less cancelled jobs: ${d.jobs.join(', ')}.` : ''}`);
    return;
  }
  console.log(`Retrying ${label}: ${d.reason}. Runner-less cancelled jobs: ${d.jobs.join(', ')}.`);
  await api(`/repos/${repo}/actions/runs/${run.id}/rerun-failed-jobs`, { method: 'POST' });
  console.log(`Requested rerun-failed-jobs for run ${run.id}.`);
}

if (process.env.RETRY_UNASSIGNED_MAIN === '1') {
  main().catch((e) => {
    console.error(e);
    process.exit(1);
  });
}

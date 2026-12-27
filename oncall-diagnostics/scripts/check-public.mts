/**
 * Check the exact Git index that would be committed. A local deployment may
 * contain private settings, so never print matched text, credentials or URLs.
 * Run from any directory before publishing the example installation.
 */
import { execFileSync } from 'node:child_process';
import { fileURLToPath } from 'node:url';
import { isIP } from 'node:net';

const root = fileURLToPath(new URL('../', import.meta.url));

/** Read Git plumbing without a shell. Object IDs come from the index. */
function git(...args: string[]): string {
  return execFileSync('git', args, { cwd: root, encoding: 'utf8', maxBuffer: 16 * 1024 * 1024 });
}

const publicHosts = new Set([
  'api.openai.com',
  'www.rfc-editor.org',
  'www.w3.org',
  'github.com',
  'grafana.com',
  'grafana.monitoring',
  'localhost',
]);

/**
 * Keep examples portable. Only documentation networks, local listeners and
 * explicitly documented service names belong in a public configuration.
 */
function exampleHost(host: string): boolean {
  if (isIP(host) === 4) {
    return /^(?:192\.0\.2|198\.51\.100|203\.0\.113|127\.0\.0)\./.test(host) || host === '0.0.0.0';
  }
  return (
    publicHosts.has(host) ||
    host.endsWith('.svc.cluster.local') ||
    /(?:^|\.)example\.(?:org|com|net|test)$/.test(host)
  );
}

const rules: Record<string, RegExp> = {
  'private key': /-----BEGIN [A-Z ]*PRIVATE KEY-----/,
  'API credential':
    /(?:sk-(?:proj-|svcacct-)?|gh[opsru]_|github_pat_|glpat-|xox[baprs]-|Bearer )[A-Za-z0-9_.-]{20,}/i,
  'literal token':
    /(?:password|token|secret|api[_-]?key)["']?\s*[:=]\s*["'][A-Za-z0-9_+./=-]{20,}["']/i,
  'cluster credentials':
    /^(?:kind:\s*Secret\s*$|stringData:|client-key-data:|client-certificate-data:)/m,
  'workstation path': /\/(?:Users|home)\/[a-zA-Z][\w.-]+\//,
  'credential URL': /https?:\/\/[^/\s@]+:[^/\s@]+@/i,
};

/** Report the category only. A single file may contain multiple findings. */
function findings(file: string, content: string): string[] {
  const problems: string[] = [];
  if (
    /(?:^|\/)(?:\.env(?:\..*)?|tmp|temp|reports|private|secrets?|.*\.(?:pem|key|kubeconfig|p12|pfx|env|html|jsonl))(?:\/|$)/i.test(
      file,
    )
  ) {
    problems.push('local-only path');
  }
  for (const [name, pattern] of Object.entries(rules)) {
    if (pattern.test(content)) problems.push(name);
  }
  const hosts = content.matchAll(/(?:https?:\/\/|Host\([`'"])([a-z0-9.-]+)/gi);
  if ([...hosts].some((match) => !exampleHost(match[1].toLowerCase())))
    problems.push('non-example host');
  const addresses = content.match(/\b(?:\d{1,3}\.){3}\d{1,3}\b/g) ?? [];
  if (addresses.some((address) => isIP(address) && !exampleHost(address)))
    problems.push('non-example address');
  return problems;
}

const entries = git('ls-files', '--stage', '-z', '--', '.').split('\0').filter(Boolean);
if (!entries.length) throw Error('No staged project files. Check the target branch and folder.');
let failures = 0;
for (const entry of entries) {
  const [header, file] = entry.split('\t');
  const [mode, object, stage] = header.split(' ');
  if (stage !== '0' || !['100644', '100755'].includes(mode)) {
    throw Error('Refusing unresolved paths, submodules or symlinks');
  }
  const problems = findings(file, git('cat-file', 'blob', object));
  if (problems.length) {
    failures++;
    console.error('%s: %s', JSON.stringify(file), problems.join(', '));
  }
}
console.log('Checked %d indexed files. Flagged %d.', entries.length, failures);
if (failures) process.exitCode = 1;

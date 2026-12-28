import { dirname } from 'node:path';

type Sizes = Record<string, number>;
const diskName = /^NodeFilesystem(?:SpaceFillingUp|AlmostOutOfSpace)$/;
const component = /^[A-Za-z0-9_.-]{1,128}$/;

/** Match the Node Exporter alerts that track available bytes. */
export function isSpaceAlert(name: unknown) {
  return typeof name === 'string' && diskName.test(name);
}

/**
 * Return the single filesystem that all alerts identify and the node allows.
 * @throws If labels disagree or the node configuration omits the mount.
 */
export function trustedMount(
  labels: Record<string, unknown>[],
  node: { mounts: readonly string[] },
) {
  const mounts = new Set(labels.map((label) => label.mountpoint ?? '/'));
  const [path] = mounts;
  if (mounts.size !== 1 || typeof path !== 'string' || !node.mounts.includes(path)) {
    throw Error('Unknown or mixed mountpoints');
  }
  return path;
}

/**
 * Choose the next directory to inspect from one level of MCP disk usage.
 * Directory totals overlap. Subtract only direct children when estimating
 * bytes held by direct files and entries omitted from the sample.
 * @throws If the root measurement is missing or inconsistent.
 */
export function summarizeUsage(path: string, data: { total_size: number; directory_sizes: Sizes }) {
  const total = data.total_size;
  if (!Number.isSafeInteger(total) || total < 0 || data.directory_sizes?.[path] !== total) {
    throw Error('Incomplete directory sample');
  }
  const children = Object.entries(data.directory_sizes)
    .filter(
      ([name, size]) =>
        name !== path &&
        dirname(name) === path &&
        !/(?:credential|secret|^\.ssh$|passwd|password|token|\.ssh|\.kube)/i.test(name) &&
        component.test(name.slice(path === '/' ? 1 : path.length + 1)) &&
        Number.isSafeInteger(size) &&
        size >= 0 &&
        size <= total,
    )
    .sort((a, b) => b[1] - a[1]);
  const direct = total - children.reduce((bytes, [, size]) => bytes + size, 0);
  const largest = children.slice(0, 4).map(([directory, bytes]) => ({ directory, bytes }));
  const next = largest[0]?.bytes > (direct >= 0 ? direct : 0) ? largest[0].directory : undefined;
  return { path, totalBytes: total, largest, directBytes: direct >= 0 ? direct : null, next };
}

/** Return up to five direct files of at least 1 MiB, ranked by allocated bytes. */
export function parseFiles(directory: string, text: string) {
  const files = new Map<string, number>();
  for (const line of text.split('\n')) {
    const match = /^(\d+)\t(\/[^\t\r\n]+)$/.exec(line);
    if (!match) continue;
    const [, raw, path] = match;
    const bytes = Number(raw);
    const child = path.slice(directory === '/' ? 1 : directory.length + 1);
    if (
      dirname(path) !== directory ||
      !component.test(child) ||
      child === '.' ||
      child === '..' ||
      /(?:credential|secret|^\.ssh$|passwd|password|\.pem$|\.key$|^\.env|token)/i.test(child) ||
      !Number.isSafeInteger(bytes) ||
      bytes < 1048576
    )
      continue;
    files.set(path, bytes);
  }
  return [...files]
    .map(([path, bytes]) => ({ path, bytes }))
    .sort((a, b) => b.bytes - a.bytes || a.path.localeCompare(b.path))
    .slice(0, 5);
}

/**
 * Estimate the capacity gap for a free-space goal. Each candidate assumes
 * that releasing the file would free all its allocated blocks.
 * @param goal - Free space as a percentage of total capacity.
 * @returns The projection or null for inconsistent filesystem counters.
 */
export function headroom(
  disk: { free_bytes: number; total_bytes: number; used_bytes: number },
  files: readonly { path: string; bytes: number }[],
  goal = 20,
) {
  const { free_bytes: free, total_bytes: total, used_bytes: used } = disk;
  if (
    ![free, used, total].every((n) => Number.isSafeInteger(n) && n >= 0) ||
    total <= 0 ||
    used + free > total
  )
    return null;
  const need = Math.max(0, Math.ceil((total * goal) / 100) - free);
  const proposed: string[] = [];
  let bytes = 0;
  for (const file of files) {
    if (bytes >= need) break;
    if (bytes + file.bytes > used) continue;
    bytes += file.bytes;
    proposed.push(file.path);
  }
  return {
    goalPercent: goal,
    additionalFreeBytesNeeded: need,
    conditionalCandidates: proposed,
    enoughIfReleased: bytes >= need,
    maximumReleasedBytes: bytes,
    projectedAvailablePercent: Math.round(((free + bytes) / total) * 10000) / 100,
    additionalCapacityWithoutRemovalBytes: Math.max(
      0,
      Math.ceil((total * goal - 100 * free) / (100 - goal)),
    ),
  };
}

/** Match Node Exporter alerts for free inode counts. Byte capacity can still be high. */
export function isInodeAlert(name: unknown) {
  return name === 'NodeFilesystemFilesFillingUp' || name === 'NodeFilesystemAlmostOutOfFiles';
}

/**
 * Rank directories by the distinct file paths observed below an approved mount.
 * Return only aggregate counts. A sample can miss unreadable directories and
 * multiple paths can refer to one inode, so these counts only suggest where to look.
 */
export function countEntries(mount: string, text: string) {
  const counts = new Map<string, number>();
  const seen = new Set<string>();
  const prefix = mount === '/' ? '/' : mount + '/';
  for (const line of text.split('\n')) {
    const match = /^(\d+)\t([^\t\r\n]+)$/.exec(line);
    if (!match || !match[2].startsWith(prefix) || seen.has(match[2])) continue;
    const parts = match[2].slice(prefix.length).split('/');
    if (
      parts.some(
        (s) =>
          !component.test(s) ||
          s === '.' ||
          s === '..' ||
          /(?:credential|secret|^\.ssh$|passwd|password|\.pem$|\.key$|^\.env|token)/i.test(s),
      )
    )
      continue;
    seen.add(match[2]);
    const path = dirname(match[2]);
    counts.set(path, (counts.get(path) ?? 0) + 1);
  }
  const directories = [...counts]
    .sort((a, b) => b[1] - a[1])
    .slice(0, 5)
    .map(([directory, entries]) => ({ directory, entries }));
  return { sampledFiles: seen.size, directories };
}

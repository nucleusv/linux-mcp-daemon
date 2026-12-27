/**
 * Validate one model-proposed batch against the checks the worker still permits.
 * @param remaining - Number of check attempts left in this investigation.
 * @returns The approved keys in the order requested by the model.
 * @throws If the batch exceeds the budget, repeats a key or includes an unapproved check.
 */
export function batch<Key extends string>(
  keys: unknown,
  choices: readonly Key[],
  remaining: number,
): Key[] {
  const allowed = new Set<string>(choices);
  const permits = (key: unknown): key is Key => typeof key === 'string' && allowed.has(key);
  if (
    !Array.isArray(keys) ||
    keys.length > remaining ||
    !keys.every(permits) ||
    new Set(keys).size !== keys.length
  ) {
    throw new Error('Invalid check plan');
  }
  return keys;
}

/**
 * Keep directory totals and the largest entries for the model's next request.
 * @returns A new projection. The full measurements remain available for the HTML report.
 */
export function compact(evidence: Record<string, unknown>): Record<string, unknown> {
  return Object.fromEntries(
    Object.entries(evidence).map(([name, value]) => {
      if (
        !name.startsWith('directory') ||
        !value ||
        typeof value !== 'object' ||
        !('largest' in value) ||
        !value.largest
      )
        return [name, value];
      const { path, totalBytes, directBytes, largest } = value as Record<string, unknown>;
      return [name, { path, totalBytes, directBytes, largest }];
    }),
  );
}

type Measurements = { files?: { files?: readonly { path: string }[]; unavailable?: boolean } };
type Sources = {
  logSignals?: { signals?: readonly { signal: string; count: number }[]; unavailable?: boolean };
};
/**
 * Identify measured facts that the model omitted from its diagnosis.
 * Check the leading file and a single repeated log signal. Multiple signals leave
 * the cause ambiguous, so the follow-up prompt does not pick one arbitrarily.
 * @returns Requests for missing evidence, or an empty list when no follow-up is needed.
 */
export function omissions(
  report: { cause: string; finding: string },
  measurements: Measurements,
  sources: Sources,
): string[] {
  const diagnosis = report.cause + ' ' + report.finding;
  const missing: string[] = [];
  const file = measurements.files?.files?.[0];
  if (
    file &&
    !diagnosis.includes(file.path) &&
    !diagnosis.includes(file.path.slice(file.path.lastIndexOf('/') + 1))
  ) {
    missing.push(
      'Cite a measured file and its containing directory in the cause. Explain its contribution without guessing its writer.',
    );
  }
  const signals = sources.logSignals?.signals;
  if (signals?.length === 1 && signals[0].count >= 2) {
    const [code, detail] = signals[0].signal.split(' ');
    const path = detail?.startsWith('/') ? detail : undefined;
    if (!diagnosis.includes(code) || (path && !diagnosis.includes(path))) {
      missing.push(
        'Account for the repeated scoped log error. Cite its code and resource path in the cause. If the error is unrelated, explain the conflict.',
      );
    }
  }
  return missing;
}

import type { Report } from './archive.mts';

/** Only a validated draft can become a report or enter the optional rewrite request. */
export type Analysis = Required<Omit<Report, 'evidence'>> & { evidence: string[] };
export type BilingualReport = Analysis & { ru: Analysis };

type Counters = { total_inodes: number; free_inodes: number };
type Listing = { directories: readonly { directory: string; entries: number }[] };
type Exporter = { totalInodes?: number; freeInodes?: number; availableBytes?: number };
type OptionalSample<T> = T | { unavailable: true };

/** Evidence for the affected mount. Counts of file paths can include hard links. */
export type InodeFacts = {
  mount: string;
  source: 'MCPD' | 'Prometheus';
  free: number;
  total: number;
  availableBytes?: number;
  busiest?: { directory: string; entries: number };
  target: number;
  gap: number;
};

/**
 * Derive a recovery target from a single pair of counters. Different collectors
 * can see different states, so never mix a total from one with free from the other.
 * @returns The gap to the runbook's 40% target, or undefined without valid counters.
 */
export function inodeFacts(
  mount: string,
  counters?: OptionalSample<Counters>,
  entries?: OptionalSample<Listing>,
  prometheus?: OptionalSample<Exporter>,
): InodeFacts | undefined {
  const local = counters && 'total_inodes' in counters ? counters : undefined;
  const metrics = prometheus && !('unavailable' in prometheus) ? prometheus : undefined;
  const total = local ? local.total_inodes : metrics?.totalInodes;
  const free = local ? local.free_inodes : metrics?.freeInodes;
  if (
    total == null ||
    free == null ||
    !Number.isSafeInteger(total) ||
    total <= 0 ||
    !Number.isSafeInteger(free) ||
    free < 0 ||
    free > total
  )
    return;
  // Round up: 102 free inodes out of 256 would still fall below 40%.
  const target = Math.ceil(total * 0.4);
  const bytes = metrics?.availableBytes;
  const busiest = entries && 'directories' in entries ? entries.directories[0] : undefined;
  return {
    mount,
    free,
    total,
    source: local ? 'MCPD' : 'Prometheus',
    target,
    gap: Math.max(0, target - free),
    availableBytes: bytes != null && Number.isSafeInteger(bytes) && bytes >= 0 ? bytes : undefined,
    busiest,
  };
}

/** Check both languages before sending any draft back for editing or publishing it. */
export function validReport(value: unknown): value is BilingualReport {
  const object = (v: unknown): v is Record<string, unknown> =>
    !!v && typeof v === 'object' && !Array.isArray(v);
  const plain = (v: unknown): v is string =>
    typeof v === 'string' &&
    !!v.trim() &&
    !/https?:\/\/|\bbearer\s+\S+|\brm\s+-[a-z]*[rf]\b|\bmkfs(?:\.[a-z]+)?\s+\/|\bsk-[\w-]{12,}|<\/?[a-z][^>]*>/i.test(
      v,
    );
  const list = (v: unknown): v is string[] => Array.isArray(v) && v.length > 0 && v.every(plain);
  function copy(v: unknown): v is Analysis {
    return (
      object(v) &&
      plain(v.finding) &&
      plain(v.cause) &&
      plain(v.action) &&
      plain(v.verification) &&
      list(v.options) &&
      list(v.evidence)
    );
  }
  if (!object(value)) return false;
  const ru = value.ru;
  return (
    copy(value) &&
    copy(ru) &&
    value.evidence.length === ru.evidence.length &&
    value.options.length === ru.options.length &&
    JSON.stringify(value).length <= 15000
  );
}

/**
 * Request corrections to specific claims. Mentioning a possible writer or a retention
 * policy as something to check is valid. A path alone cannot establish either.
 */
export function review(report: BilingualReport, facts?: InodeFacts): string[] {
  const issues = new Set<string>();
  const mentions = (text: string, n: number) =>
    new RegExp('(?:^|[^0-9])' + n + '(?:$|[^0-9])').test(text);
  for (const copy of [report, report.ru]) {
    const { action, verification, cause, finding } = copy;
    if (/обновление превысило срок ожидания|команда завершения|(?:0|1) из 1 (?:реплик|под)|подтвердите, какие записи|освобождени[яе] \d+ отдельных inode|выполняйте новые задания там|missed its rollout deadline|confirm processed or expired entries|free space goal/iu.test(
      [finding, cause, action, ...copy.evidence].join(' '),
    )) {
      issues.add('Use natural on-call language. Say which object failed, what stopped it and how to check it. Explain any cleanup decision in terms of the actual files and their owner.');
    }
    const text = [finding, cause, action, verification, ...copy.options, ...copy.evidence].join(
      ' ',
    );
    if (
      /\b(?:workloadState|workloadLogs|kubeState|observationSet|modelContext|logSignals|alertCount)\b|(?:\d[.,]\d{4,})%|(?:\d+ из 1 (?:цели|подов|реплики|реплик)(?![а-яё]))/iu.test(text)
    ) {
      issues.add(
        'Replace internal field names with the data source, object and reading. Use a natural sentence for a single affected object. Round percentages to at most two decimals without crossing the alert threshold.',
      );
    }
    if (
      /^(?:Investigation:|Disk alert[:.]?$|The job failed[.!]?$|Инцидент:|Ошибка задания[.!]?$)/iu.test(
        finding.trim(),
      ) ||
      /(?:below (?:its|the) (?:free space )?(?:goal|objective)|ниже цели|подтвердите, какие записи)/iu.test(
        text,
      )
    ) {
      issues.add(
        'Use a concrete headline and plain wording. Identify the resource and the measured fault instead of repeating an alert label.',
      );
    }
    if (
      /^(?:(?:monitor|observe|check) (?:it|the alert|the results|recovery|again)|проверьте (?:статус|повторно|результат)|наблюдайте)[.!]?$/iu.test(
        verification.trim(),
      )
    ) {
      issues.add(
        'Give a verifiable outcome using an observed resource or error, a repeat check and an escalation condition.',
      );
    }
    if (
      /(?:expired\s+or\s+processed|processed\s+or\s+expired|просрочен[а-яё]*\s+или\s+обработан|обработан[а-яё]*\s+или\s+просрочен)/iu.test(
        action,
      )
    ) {
      issues.add(
        'Replace lifecycle guesses with a read-only check of the measured resource. Explain what each result means and who can authorize the next step.',
      );
    }
    if (
      /^(?:check\s+(?:the\s+)?(?:owner|retention policy)|verify\s+(?:the\s+)?owner|проверьте владельца|проверьте срок хранения)[.!]?$/iu.test(
        action.trim(),
      )
    ) {
      issues.add(
        'Give a specific check, the expected observation, and a different next step if it fails.',
      );
    }
    if (!facts) continue;
    if (
      /(?:^|[.?!]\s+)(?:delete|purge|remove)\s+(?:all|the (?:oldest|largest)|[0-9]+)\s+(?:files|folders|entries)|(?:^|[.?!]\s+)(?:удалите|очистите)\s+(?:все|[0-9]+|самые старые)/iu.test(
        action,
      )
    ) {
      issues.add(
        'A file count does not justify deleting those files. Preserve the data and identify the process before recommending a change.',
      );
    }
    const evidence = [finding, cause, ...copy.evidence].join(' ');
    const largest = facts.busiest;
    if (
      largest &&
      largest.entries > 0 &&
      (!(cause + ' ' + action).includes(largest.directory) || !mentions(evidence, largest.entries))
    ) {
      issues.add(
        'Name the measured directory in the cause or action. Explain why its entry count makes it the first place to look.',
      );
    }
    if (
      !/inode|инод|индексн[а-яё]+ дескриптор/iu.test(evidence) ||
      !mentions(evidence, facts.free) ||
      !mentions(evidence, facts.total)
    ) {
      issues.add(
        'State the observed free and total inode counts. Distinguish a shortage of file slots from a shortage of bytes.',
      );
    }
    if (
      /(?:^|[.?!]\s+)(?:the |a )?(?:import|export|batch|backup|cache|cleanup|mail|queue|worker|cron|scheduled|application|kubernetes|nginx|session|job)\b[^.?!]{0,50}\b(?:created|produced|owns|wrote|left|generated|filled)\b|(?:^|[.?!]\s+)(?:задача|задание|сервис|воркер|процесс|кэш|очередь|приложение)\s+[^.?!]{0,30}(?:создал|записал|заполнил|оставил)/iu.test(
        finding + ' ' + cause,
      )
    ) {
      issues.add(
        'The scan shows paths and counts only. Remove unsupported claims about a writer, schedule or business process.',
      );
    }
    if (
      facts.gap &&
      (!mentions(evidence + ' ' + action, facts.gap) || !/(?:minute|минут)/iu.test(action))
    ) {
      issues.add(
        'Name the gap in free inodes, not a quota of files to delete. Give the interval for comparing counts.',
      );
    }
    if (
      facts.gap &&
      (!action.includes(facts.mount) ||
        !/(?:df -i|inode|инод|дескриптор)/iu.test(action) ||
        !/(?:if |otherwise|если |иначе)/iu.test(action))
    ) {
      issues.add(
        'Name the mount, how to compare two inode readings and what to do if the count keeps falling. Include the alternative when the writer is unknown.',
      );
    }
    if (
      !mentions(verification, facts.target) ||
      !/(?:two|2|дв[аую]|двух)/iu.test(verification) ||
      !/(?:alert|алерт|оповещ)/iu.test(verification) ||
      !/(?:inode|инод|дескриптор)/iu.test(verification)
    ) {
      issues.add(
        'Use the calculated target inode count, two consecutive measurements, and the alert state to verify recovery. State what to do if they disagree.',
      );
    }
  }
  return [...issues];
}

/**
 * Provide a measured explanation even if the editor times out. File paths
 * are evidence, never executable input. Only include an example for simple
 * allowlisted Linux paths, and never suggest a recursive scan of the host root.
 */
export function inodeGuide(facts: InodeFacts): BilingualReport {
  const { mount, total, free, target, gap, busiest, availableBytes, source } = facts;
  const percent = Number(((100 * free) / total).toFixed(2));
  const entry = busiest && busiest.entries > 0 ? busiest : undefined;
  const location = entry?.directory ?? mount;
  const path =
    /^\/(?:[A-Za-z0-9_.-]+\/)*[A-Za-z0-9_.-]*$/.test(mount) &&
    !mount.split('/').some((component) => component === '.' || component === '..');
  const df = path ? 'df -i -- ' + mount : '';
  const scan =
    path && mount !== '/' && total <= 10000 ? 'du --inodes -x --max-depth=1 -- ' + mount : '';
  const figures = `${free} / ${total} (${percent}%)`;
  const en = [`${source}: ${figures} inodes free on ${mount}.`];
  const ru = [
    `${source}: на ${mount} свободно ${free} из ${total} inode (${String(percent).replace('.', ',')} %).`,
  ];
  if (entry) {
    en.push(
      `The scan counted ${entry.entries} file paths in ${location}. Hard links can share one inode.`,
    );
    ru.push(
      `При обходе в ${location} насчитали ${entry.entries} путей к файлам. У нескольких жёстких ссылок может быть один inode.`,
    );
  }
  if (availableBytes != null) {
    en.push(`Prometheus: ${availableBytes} bytes available on ${mount}.`);
    ru.push(`Prometheus: на ${mount} доступно ${availableBytes} байт.`);
  }
  const steps = df
    ? `Run ${df} twice, one minute apart.`
    : `Compare two free inode readings for ${mount} a minute apart.`;
  const checks = df
    ? `Дважды выполните ${df} с интервалом в минуту.`
    : `Сравните два замера свободных inode на ${mount} с интервалом в минуту.`;
  const inspect = scan ? ` Compare the counts from ${scan} over the same interval.` : '';
  const compare = scan ? ` За тот же интервал сравните результаты ${scan}.` : '';
  const need = gap
    ? `To reach 40% free with the same capacity, ${gap} more inodes must become available.`
    : 'The latest count meets the 40% recovery target.';
  const goal = gap
    ? `До запаса в 40 % не хватает ${gap} свободных inode.`
    : 'По последнему замеру целевой запас в 40 % уже есть.';
  en.push(need);
  ru.push(goal);
  const follow = gap
    ? `If the free inode count falls, compare new paths in ${location} with process logs for the same minute. If you identify the writer, ask the service owner to slow file creation or use another volume with enough inodes. Otherwise, leave the files in place and escalate with the counts.`
    : 'If the count is stable, compare it with the alert window before changing anything.';
  const next = gap
    ? `Если свободных inode становится меньше, сопоставьте новые пути в ${location} с журналами процессов за ту же минуту. Если нашли источник, попросите владельца сервиса ограничить создание файлов или выбрать том с запасом inode. Если источник неизвестен, оставьте файлы на месте и передайте замеры специалисту по хранению данных.`
    : 'Если число свободных inode стабильно, сравните его с данными на момент алерта до любых изменений.';
  return {
    finding: `${free} of ${total} inodes are free on ${mount}`,
    evidence: en,
    cause:
      (entry ? `The scan found the most paths in ${location}. ` : '') +
      'An inode is a record for a file or directory. Without a free record, file creation can fail even when bytes remain.',
    options: ['We do not know which process created the files or whether any can be removed.'],
    action: `${steps}${inspect} ${follow}`,
    verification: `Check that two samples one minute apart show at least ${target} free inodes on ${mount} and that the alert clears. If it stays active, compare the forecast and mount labels with the rule.`,
    ru: {
      finding: `На ${mount} свободно ${free} из ${total} inode`,
      evidence: ru,
      cause:
        (entry ? `При обходе больше всего путей к файлам нашли в ${location}. ` : '') +
        'Для создания нового файла нужен свободный inode. Это запись о файле или каталоге. Когда такие записи закончатся, создать файл может не получиться даже при наличии места на диске.',
      options: ['Неизвестно, какой процесс создал файлы и какие из них можно удалить.'],
      action: `${checks}${compare} ${next}`,
      verification: `Проверьте, что на ${mount} свободно хотя бы ${target} inode по двум замерам с интервалом в минуту и алерт снят. Если он активен, сверьте прогноз и точку монтирования с правилом.`,
    },
  };
}

/**
 * Spend at most one editorial request on all missing facts and clarity issues.
 * The caller owns the investigation deadline. This callback can only submit
 * text and cannot request another host measurement.
 */
export async function editOnce(
  draft: unknown,
  facts: InodeFacts | undefined,
  gaps: (copy: Analysis) => string[],
  rewrite: ((issues: string[], draft: BilingualReport) => Promise<unknown>) | undefined,
): Promise<BilingualReport | undefined> {
  if (!validReport(draft)) return facts ? inodeGuide(facts) : undefined;
  const issues = [...gaps(draft), ...review(draft, facts)];
  if (!issues.length) return draft;
  if (rewrite) {
    try {
      const candidate = await rewrite(issues, draft);
      if (validReport(candidate) && !gaps(candidate).length && !review(candidate, facts).length)
        return candidate;
    } catch {
      // A failed editorial request must not discard usable measurements.
    }
  }
  return facts ? inodeGuide(facts) : draft;
}

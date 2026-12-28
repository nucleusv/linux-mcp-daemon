import { escape } from './archive.mts';

export type Language = 'en' | 'ru';
/** English template text mapped to unescaped Russian phrases for one report. */
export type Phrases = Map<string, string>;

const labels: Record<string, string> = {
  'Configuration at check time': 'Настройки на момент проверки',
  'Quota reported by Prometheus': 'Квота по данным Prometheus',
  'Source ·': 'Источник ·',
  'The metric shows the enforced limit. The original manifest was unavailable.': 'Метрика показывает действующий лимит. Исходный манифест получить не удалось.',
  'Only selected settings are shown.': 'Здесь показана часть конфигурации.',
  'What to do next': 'Что сделать дежурному',
  'How to verify recovery': 'Как проверить результат',
  'Available replicas': 'Доступные реплики',
  'Desired replicas': 'Требуемое число реплик',
  'Updated replicas': 'Обновлённые реплики',
  'Quota used': 'Доля занятой квоты',
  'Quota in use': 'Занято по квоте',
  'Quota limit': 'Лимит квоты',
  'Quota usage': 'Использование квоты',
  'Quota in force': 'Действующая квота',
  'Quota reserved': 'Зарезервировано',

  'Window start': 'Начало интервала',
  'Warning threshold': 'Порог предупреждения',
  'The drop occurred between these samples. The exact write time is unknown.':
    'Падение произошло между этими замерами. Точное время записи неизвестно.',
  'The alert marker shows when the alert fired.': 'Метка алерта показывает время его срабатывания.',
  'The drop occurred between these samples. The exact write time is unknown. The alert marker shows when the alert fired.':
    'Падение произошло между этими замерами. Метка алерта показывает время срабатывания.',
  'Alert entered the firing state': 'Алерт перешёл в состояние Firing',
  'This chart shows the available measurements.': 'На графике показаны фактические измерения.',

  'Discovered targets': 'Обнаруженные цели',
  'Failed scrapes': 'Ошибки сбора метрик',
  Host: 'Узел',
  Open: 'Активен',
  Info: 'Информация',
  normal: 'Норма',
  'No samples in this window.': 'За этот период нет измерений.',
  None: 'Нет',
  'The report failed validation.': 'Отчёт не прошёл проверку.',
  Job: 'Задание',
  'All investigations': 'Все расследования',
  'All investigations for this day →': 'История инцидента →',
  'How to verify': 'Как проверить результат',
  'Recommended action for the operator': 'Что сделать дежурному',
  'Pod readiness': 'Готовность пода',
  'No failed pod count was available.': 'Нет данных о числе подов с ошибкой.',
  'Sample node name and IP · All times in UTC':
    'Имя и адрес узла указаны для примера · Время в UTC',

  'Investigation history': 'История расследований',
  'Read the latest investigation →': 'Открыть последнее расследование →',
  'All investigations for this day': 'История инцидента',
  Conclusion: 'Вывод',
  'Read-only investigation.': 'Диагностика в режиме чтения.',
  'OnCall Diagnostics has no permission to change the monitored systems or resolve alerts. Only an authorized operator may apply the recommendations.':
    'OnCall Diagnostics может только читать данные. Изменять системы и закрывать оповещения вправе только уполномоченный специалист.',
  Node: 'Узел',
  Started: 'Начало',
  'Checked at': 'Время проверки',
  'State at check': 'Состояние при проверке',
  'Example node name and IP · All times in UTC': 'Имя и IP узла условные · Время указано в UTC',
  'What we know': 'Что удалось установить',
  'Next check': 'Что проверить дальше',
  'What we don’t know': 'Что пока неизвестно',
  Evidence: 'Данные проверки',
  'What we observed': 'Результаты проверок',
  'How to check the fix': 'Как проверить результат',
  'Recommended action': 'Рекомендация',
  'Open in Grafana ↗': 'Открыть в Grafana ↗',
  'Open this panel in Grafana ↗': 'Открыть панель в Grafana ↗',
  'CPU usage during the investigation': 'Загрузка процессора во время расследования',
  'Grafana snapshot · UTC': 'Снимок Grafana · UTC',
  'No data': 'Нет данных',
  Alert: 'Алерт',
  Unknown: 'Нет данных',
  unknown: 'Неизвестно',
  Incident: 'Инцидент',
  'Controlled test': 'Контролируемый тест',
  warning: 'Предупреждение',
  critical: 'Критический',
  firing: 'Активен',
  resolved: 'Закрыт',
  acknowledged: 'Принят в работу',
  silenced: 'Уведомления отключены',
  'Mount point': 'Точка монтирования',
  'Application logs': 'Журналы приложения',
  'Log search': 'Поиск в журналах',
  'No matching log entries': 'Подходящих записей нет',
  'No matching error code in the selected sample.': 'В выборке нет подходящих кодов ошибок.',
  'Log samples were unavailable for this window.': 'Не удалось получить журналы за этот период.',
  'Matching errors in the logs': 'Найденные ошибки',
  'No free space reading was available.': 'Нет данных о свободном месте.',
  'The graph shows when the pod failed. It does not tell us why.':
    'График показывает, когда под завершился с ошибкой. Причину нужно искать в журналах.',
  'Free inodes': 'Доля свободных inode',
  'Inodes available': 'Свободные inode',
  'Free disk space': 'Свободное место на диске',
  'Available space': 'Доступное место',
  'Job marked as failed': 'Задание завершилось с ошибкой',
  'Failed pods in this Job': 'Поды с ошибкой в этом задании',
  'Containers that stopped with an error': 'Контейнеры, завершившиеся с ошибкой',
  'CPU busy · 5 min average': 'Загрузка процессора · среднее за 5 минут',
  'Available memory': 'Доступная память',
  'MCPD · Disk usage': 'MCPD · Использование диска',
  'Largest files on this disk': 'Самые большие файлы на диске',
  'Directory sizes · nested totals overlap': 'Размеры каталогов с учётом вложенных папок',
  Path: 'Путь',
  'Space used': 'Занято',
  Yes: 'Да',
  No: 'Нет',
  'Ingress and Service checks': 'Проверки Ingress и Service',
  'Kubernetes events and application logs': 'События Kubernetes и журналы приложения',
  'Kubernetes events': 'События Kubernetes',
  'Ingress path configured (1 = yes)': 'Маршрут Ingress настроен (1 = да)',
  'Pod ready (1 = yes)': 'Под готов (1 = да)',
  'No verified measurements.': 'Нет подтверждённых измерений.',
  'Unconfirmed.': 'Причина не подтверждена.',
  'Verify the alert labels and node map.': 'Сверьте метки алерта с картой узлов.',
  'Review the integration and target.': 'Проверьте интеграцию и выбранный узел.',
  'Repeat the investigation with a confirmed target.': 'Уточните узел и повторите расследование.',
  'No successful host measurements.': 'Не удалось получить данные с узла.',
  'The available evidence is insufficient to confirm the cause.':
    'Собранных данных недостаточно для подтверждения причины.',
  'Verify MCP access and compare the incident window with historical measurements.':
    'Проверьте доступ к MCP и сравните метрики за время инцидента с историческими данными.',
  'Check the test pipeline.': 'Проверьте цепочку тестовых оповещений.',
  'Confirm the affected service and repeat the relevant read-only check.':
    'Уточните затронутый сервис и повторите проверку в режиме чтения.',
  'Investigation incomplete': 'Расследование не завершено',
  'OnCall supplied no usable alert payload. Check the integration format.':
    'Данные алерта из OnCall не удалось прочитать. Проверьте формат интеграции.',
  'Root cause unconfirmed. The alert does not match the local node and service map. No host checks ran. Verify the node, namespace and service labels.':
    'Причину установить не удалось. Метки алерта не совпадают с картой узлов и сервисов. Проверки узла не запускались. Сверьте узел, пространство имён и сервис.',
  'Investigation interrupted. Check the alert payload and diagnostics service logs.':
    'Расследование прервано. Проверьте данные алерта и журнал службы диагностики.',
  'Root cause unconfirmed.': 'Причина не подтверждена.',
  Run: 'Запуск',
  open: 'Открыт',
  'Up to 30 matches. An ellipsis marks a filtered line.':
    'До 30 совпадений. Многоточие обозначает сокращённую строку.',
  'No host measurements succeeded.': 'Нет данных с узла.',
  'No successful measurements. Check source availability.':
    'Не удалось получить измерения. Проверьте источники данных.',
  'AI analysis unavailable. Check the diagnostics service log.':
    'Анализ недоступен. Проверьте журнал службы диагностики.',
  'OpenAI API key is not configured. No AI analysis ran.':
    'Ключ OpenAI не настроен. Модель не запускалась.',
  'No verified host measurements.': 'Нет подтверждённых данных с узла.',

  Service: 'Сервис',
  Investigation: 'Расследование',
  Critical: 'Критический',
  Warning: 'Предупреждение',
  Firing: 'Активен',
  Resolved: 'Закрыт',
  info: 'Для сведения',
};

/** Resolve report-specific copy before template labels and localized time or quantity patterns. */
function russian(text: string, translations: Phrases): string {
  if (text.includes(' UTC – '))
    return text
      .split(' – ')
      .map((x) => russian(x, translations))
      .join(' – ');
  if(text.startsWith('Free inodes ·')) return text.replace('Free inodes ·','Свободные inode ·');
  if(text.startsWith('Free disk space ·'))return text.replace('Free disk space ·','Свободное место ·');
  if(text==='No samples')return 'Нет замеров';
  if(text==='First measurement')return 'Первый замер';
  const copy = translations.get(text) ?? (Object.hasOwn(labels, text) ? labels[text] : undefined);
  if (typeof copy === 'string') return copy;
  if (/^\d{1,2} [A-Z][a-z]{2} \d{4}/.test(text)) {
    const [date, ...suffix] = text.split(', ');
    const stamp = Date.parse(date + ' 00:00 UTC');
    if (Number.isFinite(stamp)) {
      const ruDate = new Date(stamp).toLocaleDateString('ru-RU', {
        timeZone: 'UTC',
        day: 'numeric',
        month: 'long',
        year: 'numeric',
      });
      return [ruDate, ...suffix].join(', ');
    }
  }
  return text
    .replace(/^Free space fell · /, 'Падение · ')
    .replace(/^Alert fired · /, 'Алерт · ')
    .replace(/^Last measurement · /, 'Последний замер · ')
    .replace(/^Window start · /, 'Начало интервала · ')
    .replace(/^Free space · /, 'Свободное место · ')
    .replace(/^┄ Warning threshold · /, '┄ Порог предупреждения · ')
    .replace(/(\d+)[.](\d+)%/g, '$1,$2 %')
    .replace(/^(.*) · Investigation history$/, '$1 · История расследований')
    .replace(/^Prometheus · (\d+) samples · UTC/, 'Prometheus · Число измерений: $1 · UTC')
    .replace(/^No matching log entries$/, 'Совпадений в журналах нет')
    .replace(/^Available RAM: /, 'Доступно памяти: ')
    .replace(/^Load \(1\/5\/15 min\): /, 'Средняя нагрузка за 1, 5 и 15 минут: ')
    .replace(
      /^Review the alert window starting at (.+)\.$/,
      'Проверьте данные с момента срабатывания алерта ($1).',
    )
    .replace(/^(.+) filesystem: ([0-9.]+)% used$/, 'На $1 занято $2 %.')
    .replace(/^([0-9.]+)% used$/, 'Занято $1 %')
    .replace(/^Last checked at /, 'Последняя проверка в ')
    .replace(
      /^Root cause unconfirmed\. (.+)$/,
      (_, reason) =>
        'Причину установить не удалось. ' +
        (Object.hasOwn(labels, reason) ? labels[reason] : reason),
    )
    .replace(/^Available memory: /, 'Доступно памяти: ')
    .replace(/^(.+) filesystem: ([\d.]+)% used$/, 'На $1 занято $2 %.')
    .replace(
      /^Prometheus counted (\d+) failed pods? in this Job\.$/,
      'Число подов с ошибкой в задании по данным Prometheus: $1.',
    )
    .replace(/^Investigation history · /, 'История расследований · ')
    .replace(/^Latest report · /, 'Последний отчёт · ')
    .replace(/^All investigations \(/, 'Все расследования (')
    .replace(/^Investigation (\d+) · /, 'Расследование $1 · ')
    .replace(
      /^Check the alert window starting at (.+)\.$/,
      'Проверьте данные с момента срабатывания алерта ($1).',
    )
    .replace(/^\s*Run /, 'Запуск ')
    .replace(/^Model requests: /, 'Запросов к модели: ')
    .replace(/^MCP checks: /, 'Проверок MCP: ')
    .replace(/^More node metrics \(/, 'Другие метрики узла (')
    .replace(/^Log entries \(/, 'Записи журнала (')
    .replace(
      /^Up to (\d+) matches\. An ellipsis marks a filtered line\.$/,
      'До $1 записей. Многоточием отмечено сокращение строки.',
    )
    .replace(' · First sample ', ' · Первое измерение ')
    .replace(
      /^The app logged the same error (\d+) times\.$/,
      'Повторений одной ошибки в журнале: $1.',
    )
    .replace(/^The app could not find (\/.+)\.$/, 'Приложение не нашло файл $1.')
    .replace(
      /^At the last check, ([0-9.]+)% of the disk was free\.$/,
      (_, v) => 'Свободное место при проверке — ' + v.replace('.', ',') + ' %',
    );
}

/**
 * Localize text slots in the report templates and escape each translated value once.
 * @param translations - English source phrases paired with their Russian equivalents.
 * @returns Localized HTML with code blocks, styles, scripts and URLs preserved.
 */
export function translate(html: string, translations: Phrases) {
  const words = new Map([...translations].map(([en, ru]) => [escape(en), ru]));
  return html
    .replace(/<(style|script|code|pre)\b[^>]*>[\s\S]*?<\/\1>|<[^>]*>|[^<]+/gi, (chunk) => {
      if (chunk.startsWith('<')) return chunk;
      const text = chunk.trim();
      if (!text) return chunk;
      const separator = text.indexOf(' · ');
       const title = separator > 0 ? words.get(text.slice(separator + 3)) : undefined;
       const localized = title ? text.slice(0, separator + 3) + title : russian(text, words);
      return localized === text ? chunk : chunk.replace(text, () => escape(localized));
    })
    .replace(
      /aria-label="([^"]+) in UTC"/g,
      (_, label) => 'aria-label="' + escape(russian(label, words)) + ' · UTC"',
    );
}

/**
 * Add the language switcher and carry the selected language into report links.
 * @param html - A report, history or catalog document generated by this service.
 */
export function page(html: string, language: Language, translations: Phrases) {
  const ru = language === 'ru';
  const name = ru ? 'Язык отчёта' : 'Report language';
  const tab = (lang: Language, label: string) =>
    `<a lang="${lang}" hreflang="${lang}" href="?lang=${lang}"${lang === language ? ' aria-current="page"' : ''}>${label}</a>`;
  const tabs = `<div class="languages" role="navigation" aria-label="${name}">${tab('en', 'English')}${tab('ru', 'Русский')}</div>`;
  const css = `<style>.languages{display:flex;width:fit-content;gap:3px;margin:15px 0 0 auto;padding:3px;border:1px solid #c6d4dc;background:#fff;border-radius:10px}.languages a{font:600 14px/1.5 system-ui,sans-serif;color:#335061;padding:6px 16px;text-decoration:none;border-radius:7px}.languages a:hover{background:#e4f4f2}.languages [aria-current]{color:white;background:#07685e}.languages a:focus-visible{outline:3px solid #d77c12;outline-offset:2px}@media print{.languages{display:none}}</style>`;
  // Older reports used the daily label for a link that only lists this incident.
  const source = html.replace(
    /(href="(?:\.\/)?index\.html">)All investigations for this day →/g,
    (_, anchor) => anchor + (ru ? 'История инцидента →' : 'Incident history →'),
  );
  // Localize the complete escaped field before splitting it into individual steps.
  const body = (ru ? translate(source, translations) : source).replace(
    /(<section class="steps"><h2>[^<]+<\/h2>)<p>([^<]*)<\/p>/g,
    (original, heading, text: string) => {
      const steps = text.split(/\r?\n/).map(s => s.trim()).filter(Boolean);
      if (steps.length < 2 || steps.length > 4) return original;
      return heading + '<ol>' + steps.map(s => '<li>' + s + '</li>').join('') + '</ol>';
    },
  );
  return body
    .replace('<html lang="en">', `<html lang="${language}">`)
    .replace(
      /href="((?:\.\/)?(?:index|[a-f0-9-]{18,30})\.html)"/g,
      'href="$1?lang=' + language + '"',
    )
    .replace(
      /href="(\/oncall-reports\/I[A-Z0-9]{6,24}\/|[a-f0-9]{18}\.html)"/g,
      'href="$1?lang=' + language + '"',
    )
    .replace('</head>', css + '</head>')
    .replace(/<main[^>]*>/, (main) => main + tabs);
}

/** Keep the same array order in both languages when pairing individual phrases. */
type Copy = {
  finding: string;
  cause: string;
  action: string;
  verification: string;
  evidence?: string[];
  options?: string[];
};
/**
 * Add aligned English and Russian report fields to the supplied phrase map.
 * Skip missing translations so an incomplete report keeps its English text.
 */
export function addCopy(phrases: Phrases, report: Copy & { ru?: Copy }) {
  if (!report.ru) return;
  for (const key of [
    'finding',
    'cause',
    'action',
    'verification',
    'evidence',
    'options',
  ] as const) {
    const original = [report[key]].flat(),
      translated = [report.ru[key]].flat();
    original.forEach((item, i) => {
      const ru = translated[i];
      if (typeof item === 'string' && typeof ru === 'string' && ru.trim()) phrases.set(item, ru);
    });
  }
}

/** Prefer an explicit lang query parameter, then the report language cookie, then English. */
export function selectLanguage(query: string, cookie: string): Language {
  const param = new URLSearchParams(query).get('lang');
  if (param === 'ru' || param === 'en') return param;
  return cookie.split(/;\s*/).includes('__Host-report-language=ru') ? 'ru' : 'en';
}

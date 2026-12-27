import { createHash, timingSafeEqual } from 'node:crypto';
import type { IncomingMessage } from 'node:http';

type Fields = Record<string, unknown>;
const record = (v: unknown): v is Fields => Boolean(v) && typeof v === 'object' && !Array.isArray(v);
const groupPattern = /^I[A-Z0-9]{6,24}$/;
const limit = 4 * 1024 * 1024;

export class DeliveryError extends Error {
  status: number;
  constructor(status: number) {
    super('OnCall request rejected');
    this.status = status;
  }
}

export function decode(event: unknown, integration: string) {
  if (!record(event)) throw new DeliveryError(400);
  const group = record(event.alert_group) ? event.alert_group : {};
  const source = record(event.integration) ? event.integration : {};
  const id = event.alert_group_id ?? group.id;
  if (typeof id !== 'string' || !groupPattern.test(id) ||
      (group.id !== undefined && group.id !== id)) throw new DeliveryError(400);

  const sources = [event.integration_id, source.id, group.integration_id].filter(v => v != null);
  if (!sources.length || sources.some(v => v !== integration)) throw new DeliveryError(403);

  const details = record(event.event) ? event.event : {};
  const time = details.time ?? event.event_time;
  if (time != null && (typeof time !== 'string' || time.length > 80 || !Number.isFinite(Date.parse(time)))) {
    throw new DeliveryError(400);
  }
  const tag = createHash('sha256').update(id + ':' + (time || JSON.stringify(event))).digest('hex').slice(0,18);
  return {id, tag, event};
}

export async function receive(req: IncomingMessage, auth: Buffer, integration: string) {
  const header = Buffer.from(req.headers.authorization || '');
  if (header.length !== auth.length || !timingSafeEqual(header, auth)) throw new DeliveryError(401);
  if (Number(req.headers['content-length']) > limit) throw new DeliveryError(413);
  const chunks: Buffer[] = [];
  let bytes = 0;
  for await (const part of req) {
    bytes += part.length;
    if (bytes > limit) throw new DeliveryError(413);
    chunks.push(part);
  }
  try {
    return decode(JSON.parse(Buffer.concat(chunks).toString('utf8')), integration);
  } catch (error) {
    if (error instanceof SyntaxError) throw new DeliveryError(400);
    throw error;
  }
}

// Keep the entire authenticated envelope available to the investigation. Project
// only a few non-sensitive fields into the model request and the report.
export function alertData(event: Fields, fallback: unknown) {
  let payload = event.alert_payload ?? fallback;
  if (typeof payload === 'string') {
    try { payload = JSON.parse(payload) } catch { return null }
  }
  if (!record(payload)) return null;
  const items = Array.isArray(payload.alerts) ? payload.alerts : [];
  const common = record(payload.commonLabels) ? payload.commonLabels : {};
  const group = record(payload.groupLabels) ? payload.groupLabels : {};
  const shared = {...group, ...common};
  const alerts = items.map(item => {
    if (!record(item) || !record(item.labels)) throw new Error('Invalid grouped alert');
    return {...shared, ...item.labels};
  });
  if (!alerts.length) alerts.push({...shared,...(record(payload.labels) ? payload.labels : {})});
  return {payload, alerts, labels: alerts[0]};
}

import { createHash, timingSafeEqual } from 'node:crypto';
import type { IncomingMessage } from 'node:http';

type Fields = Record<string, unknown>;
const record = (v: unknown): v is Fields =>
  Boolean(v) && typeof v === 'object' && !Array.isArray(v);
const groupPattern = /^I[A-Z0-9]{6,24}$/;
const limit = 4 * 1024 * 1024;

/** An HTTP rejection that never includes the request body or credentials. */
export class DeliveryError extends Error {
  readonly status: number;
  constructor(status: number) {
    super('OnCall request rejected');
    this.status = status;
  }
}

export type Delivery = { id: string; tag: string; event: Fields };

/** The raw Alertmanager payload and the labels used to select a target. */
export type AlertData = {
  payload: Fields;
  alerts: Fields[];
  /** First alert after merging labels. Verify every member before selecting a node. */
  labels: Fields;
};

/**
 * Validate the group ID and every supplied integration ID before starting a run.
 * @param integration - The integration this worker is allowed to investigate.
 * @returns The full event and a run tag derived from the group and event time.
 * If the timestamp is missing, the serialized envelope distinguishes deliveries.
 * @throws DeliveryError for malformed fields (400) or an unexpected integration (403).
 */
export function decode(event: unknown, integration: string): Delivery {
  if (!record(event)) throw new DeliveryError(400);
  const group = record(event.alert_group) ? event.alert_group : {};
  const source = record(event.integration) ? event.integration : {};
  const id = event.alert_group_id ?? group.id;
  if (
    typeof id !== 'string' ||
    !groupPattern.test(id) ||
    (group.id !== undefined && group.id !== id)
  )
    throw new DeliveryError(400);

  const sources = [event.integration_id, source.id, group.integration_id].filter((v) => v != null);
  if (!sources.length || sources.some((v) => v !== integration)) throw new DeliveryError(403);

  const details = record(event.event) ? event.event : {};
  const time = details.time ?? event.event_time;
  if (
    time != null &&
    (typeof time !== 'string' || time.length > 80 || !Number.isFinite(Date.parse(time)))
  ) {
    throw new DeliveryError(400);
  }
  const tag = createHash('sha256')
    .update(id + ':' + (time || JSON.stringify(event)))
    .digest('hex')
    .slice(0, 18);
  return { id, tag, event };
}

/**
 * Authenticate the webhook before reading its JSON body.
 * @param auth - The expected Authorization header, including its scheme.
 * @returns A validated delivery after the entire UTF-8 body has arrived.
 * @throws DeliveryError on an invalid header, a body over 4 MiB, or invalid JSON or metadata.
 */
export async function receive(
  req: IncomingMessage,
  auth: Buffer,
  integration: string,
): Promise<Delivery> {
  const header = Buffer.from(req.headers.authorization || '');
  if (header.length !== auth.length || !timingSafeEqual(header, auth)) throw new DeliveryError(401);
  if (Number(req.headers['content-length']) > limit) throw new DeliveryError(413);
  // Chunked transfers can omit Content-Length. Check the actual byte count too.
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

/**
 * Merge group, common and alert labels in order of increasing precedence.
 * @param fallback - The last OnCall payload, used only when the event omits its payload or sends null.
 * @returns The original payload and merged labels, or null if the payload cannot be read as an object.
 * @throws When a member of a grouped alert has invalid labels. Dropping it could select the wrong host.
 */
export function alertData(event: Fields, fallback: unknown): AlertData | null {
  let payload = event.alert_payload ?? fallback;
  if (typeof payload === 'string') {
    try {
      payload = JSON.parse(payload);
    } catch {
      return null;
    }
  }
  if (!record(payload)) return null;
  const items = Array.isArray(payload.alerts) ? payload.alerts : [];
  const common = record(payload.commonLabels) ? payload.commonLabels : {};
  const group = record(payload.groupLabels) ? payload.groupLabels : {};
  const shared = { ...group, ...common };
  const alerts = items.map((item: unknown) => {
    if (!record(item) || !record(item.labels)) throw new Error('Invalid grouped alert');
    return { ...shared, ...item.labels };
  });
  if (!alerts.length) alerts.push({ ...shared, ...(record(payload.labels) ? payload.labels : {}) });
  return { payload, alerts, labels: alerts[0] };
}

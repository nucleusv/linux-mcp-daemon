/** Public links and the internal Grafana service endpoint from the monitoring ConfigMap. */
export type GrafanaSettings = {
  grafanaPublicUrl?: string;
  grafanaService?: string;
  grafana?: string; // Original monitoring.json schema.
};

/** Use the public HTTPS origin for operator links, accepting the legacy grafana field. */
export function publicOrigin(settings: GrafanaSettings) {
  const origin = new URL(settings.grafanaPublicUrl ?? settings.grafana ?? '');
  if (origin.protocol !== 'https:') throw Error('Grafana links require an HTTPS public URL');
  return origin.origin;
}

/**
 * Load the reader's Grafana URLs from Kubernetes or the older environment variables.
 * @returns The browser origin and the internal origin for OnCall access checks.
 * @throws If the worker settings lack either origin or contain service credentials.
 */
export function readerOrigins(env: NodeJS.ProcessEnv) {
  const settings: GrafanaSettings = JSON.parse(env.GRAFANA_CONFIG ?? '{}');
  const grafana = new URL(publicOrigin({ grafana: env.GRAFANA_ORIGIN, ...settings }));
  const service = new URL(settings.grafanaService ?? env.GRAFANA_SERVICE ?? '');
  if (!['http:', 'https:'].includes(service.protocol) || service.username || service.password) {
    throw Error('Invalid Grafana service URL');
  }
  return { grafana, plugin: service.origin };
}

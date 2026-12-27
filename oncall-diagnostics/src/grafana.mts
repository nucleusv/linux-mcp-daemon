export type GrafanaSettings = {
  grafanaPublicUrl?: string;
  grafanaService?: string;
  grafana?: string; // Original monitoring.json schema.
};

export function publicOrigin(settings: GrafanaSettings) {
  const origin = new URL(settings.grafanaPublicUrl ?? settings.grafana ?? '');
  if (origin.protocol !== 'https:') throw Error('Grafana links require an HTTPS public URL');
  return origin.origin;
}

// Only the reader uses this URL for authenticated requests to the OnCall plugin.
export function readerOrigins(env: NodeJS.ProcessEnv) {
  const settings: GrafanaSettings = JSON.parse(env.GRAFANA_CONFIG ?? '{}');
  const grafana = new URL(publicOrigin({grafana: env.GRAFANA_ORIGIN, ...settings}));
  const service = new URL(settings.grafanaService ?? env.GRAFANA_SERVICE ?? '');
  if (!['http:', 'https:'].includes(service.protocol) || service.username || service.password) {
    throw Error('Invalid Grafana service URL');
  }
  return {grafana, plugin: service.origin};
}

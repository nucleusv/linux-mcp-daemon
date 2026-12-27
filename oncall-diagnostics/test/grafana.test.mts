import { test } from 'node:test';
import assert from 'node:assert/strict';
import { publicOrigin, readerOrigins } from '../src/grafana.mts';

test('send Grafana API calls to the service and generate links for the browser', () => {
  const config = {
    grafana: 'https://previous.example.test',
    grafanaService: 'http://grafana.monitoring.svc.cluster.local/',
    grafanaPublicUrl: 'https://grafana.example.test/',
  };
  const { grafana, plugin } = readerOrigins({ GRAFANA_CONFIG: JSON.stringify(config) });
  assert.equal(plugin, 'http://grafana.monitoring.svc.cluster.local');
  assert.equal(grafana.origin, 'https://grafana.example.test');
  assert.equal(publicOrigin(config), grafana.origin);
});

test('support the previous Grafana URL and reader service variables', () => {
  const grafana = 'https://grafana.example.test';
  const service = 'http://grafana.monitoring';
  const original = readerOrigins({ GRAFANA_ORIGIN: grafana, GRAFANA_SERVICE: service });
  assert.equal(original.grafana.origin, publicOrigin({ grafana }));
  assert.equal(original.plugin, service);
  assert.throws(() => readerOrigins({ GRAFANA_ORIGIN: grafana }));
});

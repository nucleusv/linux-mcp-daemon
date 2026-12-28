import React from 'react';
import Link from '@docusaurus/Link';
import Player from './index';
import styles from './styles.module.css';

function Summary({title, children}) {
  return (
    <section>
      <h2>{title}</h2>
      <p>{children}</p>
    </section>
  );
}

/** Keep setup failures separate from calls in the recorded investigation. */
function AccessReview({audit, calls}) {
  const failed = calls.filter((call) => ['Blocked', 'SQL error', 'Denied', 'Error'].includes(call.status));
  const count = failed.length;
  return (
    <section className={styles.audit} aria-labelledby="access-and-failed-attempts">
      <h2 id="access-and-failed-attempts">Access and failed attempts</h2>
      <dl>
        <div><dt>Server</dt><dd>MCPD {audit.version}</dd></div>
        <div><dt>Linux user</dt><dd><code>{audit.user}</code></dd></div>
        <div><dt>Recorded run</dt><dd>{calls.length} steps · {count} failed</dd></div>
        <div><dt>Access</dt><dd>Read-only · MCP only</dd></div>
      </dl>
      <p>{audit.policy}</p>
      <h3>{audit.example ? 'Example permissions' : 'Permissions for this case'}</h3>
      <p>{audit.scope}</p>
      <pre><code>{audit.rules}</code></pre>
      {failed.map(call => (
        <p key={call.n}><a href={'#call-' + call.n}>Call {call.n}</a> · <code>{call.name}</code> — {call.result}</p>
      ))}
      {audit.failures.length > 0 && (
        <>
          <h3>Earlier attempts</h3>
          {audit.failures.map(({version, name, params, reason}, i) => (
            <details key={i} open={i === 0}>
              <summary>MCPD {version} · {name}</summary>
              <pre><code>{JSON.stringify(params, null, 2)}</code></pre>
              <p>{reason}</p>
            </details>
          ))}
        </>
      )}
      <p>{audit.change}</p>
      {audit.clientErrors && (
        <details>
          <summary>Client setup errors</summary>
          <p>{audit.clientErrors}</p>
        </details>
      )}
    </section>
  );
}

/** Keep the final check visible even if the test failed or access was denied. */
export default function CasePage({data}) {
  const {id, task, investigation, resolution, status, calls, highlights} = data;
  return (
    <>
      <div className={styles.summary}>
        <Summary title="Initial task">{task}</Summary>
        <Summary title="Investigation">{investigation}</Summary>
        <Summary title="Resolution">
          {status && status !== 'Verified' && <strong>{status}. </strong>}
          {resolution}
        </Summary>
      </div>

      <Player key={id} id={id} calls={calls} />

      <h2>What the checks showed</h2>
      <table>
        <thead>
          <tr><th>Call</th><th>Observation</th><th>What it tells us</th></tr>
        </thead>
        <tbody>
          {highlights.map(({n, observation, finding}) => (
            <tr key={n}>
              <td><a href={'#call-' + n} aria-label={'Go to call ' + n}>{n}</a></td>
              <td>{observation}</td>
              <td>{finding}</td>
            </tr>
          ))}
        </tbody>
      </table>
      {data.audit && <AccessReview audit={data.audit} calls={calls} />}
      <Link to="/how-it-works/50-debugging-cases-and-videos">← All 50 debugging cases and videos</Link>
    </>
  );
}

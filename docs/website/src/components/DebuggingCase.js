import React from 'react';
import Link from '@docusaurus/Link';
import useBaseUrl from '@docusaurus/useBaseUrl';

/** Load only the poster until the reader opens an investigation. */
export default function DebuggingCase({id, title, calls, duration}) {
  const poster = useBaseUrl('/debugging/' + id + '-steps.jpg');
  return (
    <Link to={`/debugging/${id}/`}>
      <img src={poster} loading="lazy" width="640" height="360" alt="" />
      <small>{id} · {duration} · {calls} steps</small>
      <strong>{title}</strong>
    </Link>
  );
}

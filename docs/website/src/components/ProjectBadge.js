import React, {useEffect, useState} from 'react';
import useDocusaurusContext from '@docusaurus/useDocusaurusContext';
import useBaseUrl from '@docusaurus/useBaseUrl';
import badgePreview from './mcpd-badge-preview.webp';

const lifetime = 48 * 60 * 60 * 1000;

/** Cache only this public image. Pages sets its own HTTP cache lifetime. */
async function readBadge(url, cacheName) {
  const cache = await caches.open(cacheName);
  const cached = await cache.match(url);
  const age = Date.now() - Number(cached?.headers.get('X-Saved-At'));
  if (cached && age >= 0 && age < lifetime) return cached.blob();

  const response = await fetch(url, {cache: 'no-cache'});
  if (!response.ok || response.headers.get('content-type') !== 'image/webp') {
    throw new Error('Unable to load the project logo');
  }
  const image = await response.blob();
  const stored = new Response(image, {
    headers: {'Content-Type': image.type, 'X-Saved-At': String(Date.now())},
  });
  await cache.put(url, stored);
  return image;
}

/** Use the full emblem in the initial HTML while the high-resolution copy loads. */
export default function ProjectBadge({size, alt = ''}) {
  const {siteConfig} = useDocusaurusContext();
  const url = useBaseUrl('/img/mcpd-badge.webp?v=' + siteConfig.customFields.badgeVersion);
  const [source, setSource] = useState(badgePreview);

  useEffect(() => {
    let active = true;
    let objectUrl;
    readBadge(url, 'mcpd-badge:' + siteConfig.baseUrl)
      .then(image => {
        if (!active) return;
        objectUrl = URL.createObjectURL(image);
        setSource(objectUrl);
      })
      .catch(() => {
        // Private browsing and storage limits can make Cache Storage unavailable.
        if (active) setSource(url);
      });
    return () => {
      active = false;
      if (objectUrl) URL.revokeObjectURL(objectUrl);
    };
  }, [url, siteConfig.baseUrl]);

  return <img src={source} alt={alt} width={size} height={size} fetchPriority="high" />;
}

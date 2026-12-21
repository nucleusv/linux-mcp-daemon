import React from 'react';
import Head from '@docusaurus/Head';
import useBaseUrl from '@docusaurus/useBaseUrl';

export default function IntroductionRedirect() {
  const introduction = useBaseUrl('/introduction/');

  return (
    <>
      <Head>
        <title>Introduction</title>
        <meta httpEquiv="refresh" content={`0; url=${introduction}`} />
      </Head>
      <a href={introduction}>Introduction</a>
    </>
  );
}

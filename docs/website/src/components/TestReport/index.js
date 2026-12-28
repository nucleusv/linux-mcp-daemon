import React, {useEffect, useRef} from 'react';
import useBaseUrl from '@docusaurus/useBaseUrl';

/** Keep the standalone report layout and language switch inside the docs sidebar. */
export default function TestReport({name, title}) {
  const src = useBaseUrl('/reports/' + name + '/');
  const frameRef = useRef(null);

  useEffect(() => {
    const frame = frameRef.current;
    let observer;

    function fitReport() {
      observer?.disconnect();
      const main = frame.contentDocument?.querySelector('main');
      if (!main) return;

      // Switching languages loads a new document. Expanding logs changes its height.
      observer = new ResizeObserver(() => {
        frame.style.height = Math.ceil(main.getBoundingClientRect().height) + 'px';
      });
      observer.observe(main);
    }

    frame.addEventListener('load', fitReport);
    // Static pages can finish loading the report before React attaches listeners.
    fitReport();
    return () => {
      frame.removeEventListener('load', fitReport);
      observer?.disconnect();
    };
  }, [src]);

  return (
    <iframe
      ref={frameRef}
      title={title}
      src={src}
      width="100%"
      height="900"
      style={{display: 'block', border: 0, borderRadius: '12px'}}
    />
  );
}

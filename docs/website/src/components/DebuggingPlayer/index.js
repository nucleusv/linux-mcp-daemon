import React, {useEffect, useRef, useState} from 'react';
import useBaseUrl from '@docusaurus/useBaseUrl';
import CodeBlock from '@theme/CodeBlock';
import styles from './styles.module.css';

function clock(seconds) {
  return Math.floor(seconds / 60) + ':' + String(Math.floor(seconds % 60)).padStart(2, '0');
}

/** Scroll only the call list. A playing video should never move the article. */
function CallSequence({calls, current, onSelect}) {
  const list = useRef(null);

  useEffect(() => {
    const container = list.current;
    const active = container.querySelector('[aria-current="step"]');
    const {top, bottom} = active.getBoundingClientRect();
    const bounds = container.getBoundingClientRect();
    if (bottom > bounds.bottom || top < bounds.top) {
      container.scrollTop += top - bounds.top - (container.clientHeight - active.offsetHeight) / 2;
    }
  }, [current]);

  return (
    <section className={styles.sequence} aria-label="Call sequence">
      <div className={styles.heading}>
        <strong>Call sequence</strong>
        <small>{calls.length} calls</small>
      </div>
      <ol ref={list}>
        {calls.map((call, index) => (
          <li key={call.n}>
            <button
              type="button"
              id={`call-${call.n}`}
              aria-current={index === current ? 'step' : undefined}
              onClick={() => onSelect(index)}>
              <span className={styles.number}>{call.n}</span>
              <span>
                <strong>{call.title}</strong>
                <small>{call.name}</small>
              </span>
              <time>{clock(call.start)}</time>
            </button>
          </li>
        ))}
      </ol>
    </section>
  );
}

/** Group both resize buttons with the volume control. Use native controls in fullscreen. */
function VideoControls({video, time, wide, onToggle}) {
  const [playing, setPlaying] = useState(false);
  const [volume, setVolume] = useState(1);
  const [duration, setDuration] = useState(0);
  const [captions, setCaptions] = useState(false);
  const [speed, setSpeed] = useState(1);

  useEffect(() => {
    const player = video.current;
    const track = player.textTracks[0];
    const update = () => {
      setPlaying(!player.paused && !player.ended);
      setVolume(player.muted ? 0 : player.volume);
      setDuration(Number.isFinite(player.duration) ? player.duration : 0);
      setSpeed(player.playbackRate);
      setCaptions(track?.mode === 'showing');
    };
    const events = ['play', 'pause', 'volumechange', 'durationchange', 'ratechange', 'ended'];
    events.forEach(name => player.addEventListener(name, update));
    player.textTracks.addEventListener('change', update);
    update();
    return () => {
      events.forEach(name => player.removeEventListener(name, update));
      player.textTracks.removeEventListener('change', update);
    };
  }, [video]);

  const [windowMode, setWindowMode] = useState(false);
  const [nativeMode, setNativeMode] = useState(false);
  const full = windowMode || nativeMode;

  useEffect(() => {
    const player = video.current;
    const sync = () => {
      const active = document.fullscreenElement === player;
      player.controls = active;
      setNativeMode(active);
    };
    player.controls = false;
    document.addEventListener('fullscreenchange', sync);
    return () => document.removeEventListener('fullscreenchange', sync);
  }, [video]);

  useEffect(() => {
    if (!windowMode) return undefined;
    const close = (event) => {
      if (event.key === 'Escape') setWindowMode(false);
    };
    video.current.controls = true;
    const oldOverflow = document.body.style.overflow;
    document.body.style.overflow = 'hidden';
    document.addEventListener('keydown', close);
    return () => {
      if (video.current) video.current.controls = false;
      document.body.style.overflow = oldOverflow;
      document.removeEventListener('keydown', close);
    };
  }, [windowMode]);

  async function toggleFullscreen() {
    const player = video.current;
    if (windowMode) {
      setWindowMode(false);
      return;
    }
    try {
      if (document.fullscreenElement === player) {
        await document.exitFullscreen();
      } else if (player.requestFullscreen && document.fullscreenEnabled) {
        await player.requestFullscreen();
      } else if (player.webkitEnterFullscreen) {
        player.webkitEnterFullscreen();
      } else {
        setWindowMode(true);
      }
    } catch {
      // In-app browsers can expose the fullscreen API but reject the request.
      setWindowMode(true);
    }
  }

  const sizeLabel = wide ? 'Show calls beside video' : 'Expand video';
  const fullLabel = full ? 'Exit fullscreen' : 'Enter fullscreen';

  return (
    <div className={styles.videoBar} data-windowed={windowMode} role="group" aria-label="Video controls">
      <button type="button" aria-label={playing ? 'Pause' : 'Play'} title={playing ? 'Pause' : 'Play'}
        onClick={() => playing ? video.current.pause() : video.current.play().catch(() => video.current.pause())}>
        <svg viewBox="0 0 24 24" aria-hidden="true">
          <path fill="currentColor" stroke="none" d={playing ? 'M5 4h5v16H5zm9 0h5v16h-5z' : 'M6 3v18l15-9z'} />
        </svg>
      </button>
      <time>{clock(time)} / {clock(duration)}</time>
      <input type="range" className={styles.seek} min="0" max={duration} value={Math.min(time, duration)}
        step="0.1" aria-label="Seek" aria-valuetext={clock(time)} disabled={!duration}
        onChange={event => { video.current.currentTime = event.target.valueAsNumber; }} />
      <select title="Playback speed" aria-label="Playback speed" value={speed}
        onChange={event => { video.current.playbackRate = Number(event.target.value); }}>
        {[0.5, 0.75, 1, 1.25, 1.5, 2].map(rate => <option key={rate} value={rate}>{rate}×</option>)}
      </select>
      <button type="button" title="English captions" aria-label="English captions" aria-pressed={captions}
        onClick={() => { video.current.textTracks[0].mode = captions ? 'hidden' : 'showing'; }}>
        CC
      </button>
      <button type="button" title={volume ? 'Mute' : 'Unmute'} aria-label={volume ? 'Mute' : 'Unmute'}
        onClick={() => {
          const player = video.current;
          player.muted = volume > 0;
          if (!player.volume) player.volume = 1;
        }}>
        <svg viewBox="0 0 24 24" aria-hidden="true">
          <path d="M3 9h4l5-4v14l-5-4H3z" fill="currentColor" />
          <path d={volume ? 'M16 8q4 4 0 8m3-11q7 7 0 14' : 'm16 9 6 6m0-6-6 6'} />
        </svg>
      </button>
      <input className={styles.volume} type="range" aria-label="Volume" min="0" max="1" step="0.05" value={volume}
        onChange={event => {
          video.current.volume = event.target.valueAsNumber;
          video.current.muted = false;
        }} />
      <button type="button" className={styles.widthToggle} onClick={onToggle}
        title={sizeLabel} aria-label={sizeLabel} aria-pressed={wide}>
        <svg viewBox="0 0 24 24" aria-hidden="true">
          <path d={wide ? 'M2 12h8m-4-4 4 4-4 4m16-4h-8m4-4-4 4 4 4' : 'M10 12H2m4-4-4 4 4 4m8-4h8m-4-4 4 4-4 4'} />
        </svg>
      </button>
      <button type="button" className={styles.fullToggle} onClick={toggleFullscreen} aria-label={fullLabel} title={fullLabel}>
        <svg viewBox="0 0 24 24" aria-hidden="true">
          <path d={full ? 'M3 9h6V3m6 0v6h6M3 15h6v6m6 0v-6h6' : 'M9 3H3v6m12-6h6v6M3 15v6h6m6 0h6v-6'} />
        </svg>
      </button>
    </div>
  );
}

/** The recording, captions and displayed exchange all use the same cue timestamps. */
export default function DebuggingPlayer({id, calls}) {
  const base = useBaseUrl('/debugging/' + id + '-steps');
  // Revoicing a recorded investigation changes its cues but keeps the original MCP timestamps.
  const revision = encodeURIComponent(calls[0].time + '-' + calls.at(-1).end);
  const video = useRef(null);
  const [time, setTime] = useState(0);
  const [wide, setWide] = useState(false);
  const index = Math.max(0, calls.findLastIndex((item) => item.start <= time));
  const call = calls[index];
  const response = time >= call.answer;
  const last = index === calls.length - 1;

  function jump(to, reply = false, play = true) {
    const target = calls[to];
    if (!target) return;
    const start = reply ? target.answer : target.start;
    video.current.currentTime = start;
    setTime(start);
    if (play) {
      const player = video.current;
      player.play().catch((error) => {
        // Rapid seeks can cancel a pending play request.
        if (error.name !== 'AbortError') player.pause();
      });
    }
  }

  useEffect(() => {
    function followLink() {
      const match = location.hash.match(/^#call-(\d+)$/);
      if (!match || !calls[Number(match[1]) - 1]) return;
      jump(Number(match[1]) - 1, false, false);
      video.current.scrollIntoView({block: 'center'});
    }
    followLink();
    window.addEventListener('hashchange', followLink);
    return () => window.removeEventListener('hashchange', followLink);
  }, [calls]);

  const sync = (event) => setTime(event.currentTarget.currentTime);
  const btn = 'button button--secondary button--sm';
  return (
    <div className={styles.walkthrough}>
      <div className={styles.layout} data-wide={wide}>
        <CallSequence calls={calls} current={index} onSelect={jump} />
        <div className={styles.screen}>
          <div className={styles.playerHeader}>
            <span>Call {call.n} of {calls.length} · <code>{call.name}</code></span>
            <div className={styles.actions}>
              <div role="group" aria-label="Selected exchange">
                <button className={btn} aria-pressed={!response} onClick={() => jump(index)}>Request</button>
                <button className={btn} aria-pressed={response} onClick={() => jump(index, true)}>Response</button>
              </div>
            </div>
          </div>
          <video
            ref={video}
            src={base + '.mp4?v=' + revision}
            poster={base + '.jpg?v=' + revision}
            controls
            onClick={event => {
              const player = event.currentTarget;
              if (player.controls) return;
              if (player.paused) player.play().catch(() => player.pause());
              else player.pause();
            }}
            playsInline
            preload="metadata"
            aria-label={id + ' investigation'}
            onTimeUpdate={sync}
            onSeeked={sync}>
            <track kind="captions" src={base + '.vtt?v=' + revision} srcLang="en" label="English" />
          </video>
          <VideoControls video={video} time={time} wide={wide} onToggle={() => setWide(value => !value)} />
          <p className={styles.caption}>{response ? call.reply : call.request}</p>
          <div className={styles.controls}>
            <div>
              <button className={btn} disabled={!index} onClick={() => jump(index - 1)}>← Previous</button>
              <button className={btn} onClick={() => jump(index)}>Replay</button>
              <button className={btn} onClick={() => jump(last ? 0 : index + 1)}>{last ? 'Start over' : 'Next →'}</button>
            </div>
          </div>
        </div>
      </div>

      <details className={styles.exchange}>
        <summary>Recorded exchange · Call {call.n} · {call.status}</summary>
        <p>{call.name} · {call.time.slice(0, 19).replace('T', ' ')} UTC</p>
        <CodeBlock title="Request · Selected arguments" language="json">
          {JSON.stringify(call.params, null, 2)}
        </CodeBlock>
        <CodeBlock title="Response · Selected lines" language="text">{call.result}</CodeBlock>
      </details>
    </div>
  );
}

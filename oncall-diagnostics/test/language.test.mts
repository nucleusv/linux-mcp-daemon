import test from 'node:test';
import assert from 'node:assert/strict';
import {addCopy,selectLanguage,page,translate} from '../src/language.mts';
import {signals} from '../src/monitoring.mts';

const html='<!doctype html><html lang="en"><head><title>Investigation history</title></head><body><main>'+
  '<h1>Investigation history · 27.12.2026</h1><a href="./index.html">Conclusion</a>'+
  '<a href="15-04-39-f1249d1a2284ddfff0.html">Investigation 1 · 12:04:39 UTC</a>'+
  '<a href="https://grafana.example.test/d/x?from=11&amp;to=12">Evidence</a></main></body></html>';

test('keep language across history links, with an explicit choice taking precedence',()=>{
  const env='a=1; __Host-report-language=ru';
  assert.equal(selectLanguage('',env),'ru');
  assert.equal(selectLanguage('lang=en',env),'en');
  assert.equal(selectLanguage('lang=/bad',''),'en');
  const ru=page(html,'ru',new Map());
  assert.match(ru,/<html lang="ru">/);
  assert.match(ru,/История расследований · 27.12.2026/);
  assert.match(ru,/href="\.\/index.html\?lang=ru"/);
  assert.match(ru,/ff0.html\?lang=ru"/);
  assert.match(ru,/href="https:\/\/grafana.example.test\/d\/x\?from=11&amp;to=12"/);
  assert.equal(ru.match(/aria-current="page"/g)?.length,1);
  assert.ok(page(html,'en',new Map()).includes('Investigation history'));
});

test('escape model prose once and preserve original log lines, URLs and chart data',()=>{
  const en={finding:'No space & no writes',cause:'Failure',action:'Verify',verification:'Read again',evidence:['I/O error']};
  const ru={finding:'Нет места <img> & ошибка записи',cause:'Сбой',action:'Проверьте',verification:'Повторите проверку',evidence:['Ошибка ввода-вывода']};
  const copy=new Map<string,string>();
  addCopy(copy,{...en,ru});
  assert.equal(translate('<h1>No space &amp; no writes</h1><p>I/O error</p><code>Failure</code><path d="M0 1"/>',copy),
    '<h1>Нет места &lt;img&gt; &amp; ошибка записи</h1><p>Ошибка ввода-вывода</p><code>Failure</code><path d="M0 1"/>');
});

test('extract bounded Linux evidence and discard unrelated log text',()=>{
  const msg=(v:string)=>JSON.stringify({_msg:v});
  assert.equal(signals(msg('EMFILE open handles: 31 soft limit: 48'))[0].signal,'EMFILE openHandles=31 softLimit=48');
  assert.equal(signals(msg('ENOSPC fs blocks 1024 available 0 block size 4096 requested 5242880'))[0].signal,
    'ENOSPC blocks=1024 available=0 blockSize=4096 requestedBytes=5242880');
  assert.equal(signals(msg('EACCES mode 0 owner 1001 uid 1001'))[0].signal,'EACCES mode=0 owner=1001 uid=1001');
  assert.equal(signals(msg('EROFS root mount options ro,relatime'))[0].signal,'EROFS rootMount=ro');
  assert.equal(signals(msg('EMFILE open handles: 31 soft limit: 48 private-data'))[0].signal,'EMFILE');
});

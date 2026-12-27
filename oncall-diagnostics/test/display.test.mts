import {test} from 'node:test';
import assert from 'node:assert/strict';
import {localDay,localClock,operatorView,exploreRange} from '../src/display.mts';

test('use the same incident clock for the archive and chart labels',()=>{
 const stamp=Date.parse('2026-12-27T21:42:20Z');
 assert.equal(localClock(stamp),'00:42:20');
 assert.equal(localDay(stamp),'2026-12-28');
 assert.equal(operatorView('<time>15:42:20 UTC</time><text>15:43:20</text><code>15:43:20 UTC</code>',true),
 '<time>18:42:20 МСК</time><text>18:43:20</text><code>15:43:20 UTC</code>');
});

test('open the measured interval with a short panel ID and stable Unix time bounds',()=>{
 const url=new URL('https://grafana.example.com/explore');
 const query={datasource:'prometheus',queries:[{expr:'up'}]};
 const from=Date.parse('2026-12-27T15:20:48Z');
 const to=from+1800000;
 exploreRange(url,query,from/1000,to/1000);
 const panels=JSON.parse(url.searchParams.get('panes')!);
 assert.deepEqual(panels.rca.range,{from:String(from),to:String(to)});
 assert.equal(url.searchParams.get('timezone'),'Europe/Moscow');
 assert.equal(url.searchParams.get('from'),String(from));
 const old=new URL(url);
 old.searchParams.set('panes',JSON.stringify({proof:panels.rca}));
 const html=operatorView('<a href="'+old.href.replaceAll('&','&amp;')+'">Explore</a>',false);
 const link=new URL(html.split('"')[1].replaceAll('&amp;','&'));
 assert.equal(link.searchParams.get('panes'),url.searchParams.get('panes'));
});

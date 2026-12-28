import test from 'node:test';
import assert from 'node:assert/strict';
import {countEntries, isInodeAlert} from '../src/disk.mts';

test('inode pressure is distinct from low free bytes',()=>{
  assert.ok(isInodeAlert('NodeFilesystemAlmostOutOfFiles'));
  assert.ok(isInodeAlert('NodeFilesystemFilesFillingUp'));
  assert.equal(isInodeAlert('NodeFilesystemAlmostOutOfSpace'),false);
});

test('count each measured file once and keep only scoped directory counts',()=>{
  const result=countEntries('/data',[
    '0\t/data/queue/first','0\t/data/queue/first','1\t/data/queue/second',
    '4096\t/data/other/last','1\t/data/../outside','1\t/data2/other',
    '1\t/data/.ssh/key','1\t/data/credentials/file','broken'
  ].join('\n'));
  assert.deepEqual(result,{sampledFiles:3,directories:[
    {directory:'/data/queue',entries:2},{directory:'/data/other',entries:1}
  ]});
});

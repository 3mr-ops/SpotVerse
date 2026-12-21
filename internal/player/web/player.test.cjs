const assert = require('node:assert/strict');
const fs = require('node:fs');
const vm = require('node:vm');
const timers = new Map();
const instances = [];
const intervals = new Map();
const events = [];
const elements = [];
let rejectEnd = false;
let timerID = 0;
let now = 0;
class Hls {
  static Events = { ERROR: 'error' };
  static ErrorTypes = {};
  constructor(config) { this.config = config; this.starts = []; instances.push(this); }
  on() {}
  loadSource() {}
  attachMedia(audio) { this.audio = audio; }
  stopLoad() { this.stopped = true; }
  startLoad(position) { this.starts.push(position); this.stopped = false; }
  destroy() { this.destroyed = true; }
}
// made is how many elements there were when the page last took an action.
const session = { handlers: {}, setActionHandler(action, fn) { this.handlers[action] = fn; this.made = elements.length; } };
const context = vm.createContext({
  Hls, window: {}, navigator: { mediaSession: session },
  MediaMetadata: class { constructor(info) { Object.assign(this, info); } },
  AbortSignal, performance: { now: () => now },
  fetch: (url, options) => {
    const event = JSON.parse(options.body);
    events.push(event);
    return Promise.resolve({ ok: !(rejectEnd && event.type === 'ended'), status: 503 });
  },
  setInterval: (fn) => { intervals.set(++timerID, fn); return timerID; },
  clearInterval: (id) => intervals.delete(id),
  setTimeout: (fn) => { timers.set(++timerID, fn); return timerID; },
  clearTimeout: (id) => timers.delete(id),
  document: { body: { append() {} }, createElement: () => {
    const element = {
      currentTime: 0, duration: 250, readyState: 1, paused: false, seeking: false,
      buffered: { length: 1, start: () => 220, end: () => 250 },
      handlers: {},
      addEventListener(name, fn) { this.handlers[name] = fn; },
      play() { this.paused = false; return Promise.resolve(); },
      pause() { this.paused = true; }, remove() { this.removed = true; },
      removeAttribute(name) { delete this[name]; }, load() { this.loads = (this.loads || 0) + 1; },
    };
    elements.push(element);
    return element;
  } },
});
const source = fs.readFileSync(__dirname + '/player.html', 'utf8').match(/<script>([\s\S]*?)<\/script>/)[1];
vm.runInContext(source, context);
context.vinyl = context.window.vinyl;
const player = context.vinyl;
// The system receives the track and its cover as metadata; replacing it
// keeps next/previous/seek actions available on the current page.
player.meta({ title: 'Song', artist: 'Singer', album: 'Album', artwork: 'data:image/png;base64,aA==' });
assert.equal(session.metadata.title, 'Song');
assert.equal(session.metadata.artist, 'Singer');
assert.equal(session.metadata.artwork[0].src, 'data:image/png;base64,aA==');
assert.equal(typeof session.handlers.nexttrack, 'function');
assert.equal(typeof session.handlers.seekto, 'function');
// A short pause reuses the pipeline; a longer one stops loading and resumes at its position.
player.load(1);
const first = instances[0];
player.play(1);
player.pause(1);
player.play(1);
assert.equal(timers.size, 0);
assert.equal(first.starts.length, 0);
player.pause(1);
const expired = [...timers.values()][0];
timers.clear();
expired();
assert.equal(first.stopped, true);
first.audio.currentTime = 23;
player.play(1);
assert.deepEqual(first.starts, [23]);
assert.equal(first.config.backBufferLength, 30);
// Switching tracks cancels old pause callbacks and never stops the new track.
player.pause(1);
const stale = [...timers.values()][0];
player.load(2);
stale();
assert.equal(timers.size, 0);
assert.equal(first.destroyed, true);
assert.equal(first.audio.removed, true);
assert.equal(instances[1].stopped, undefined);
player.pause(2);
player.unload(2);
assert.equal(timers.size, 0);
// The prepared element buffers alongside the current track and is reused
// after its end. Replacing a standby releases only that standby.
player.load(101);
player.play(101);
const original = elements.at(-1);
player.load(102, null, 0, true);
const obsolete = elements.at(-1);
player.load(103, null, 0, true);
const prepared = elements.at(-1);
assert.equal(obsolete.removed, true);
assert.equal(original.removed, undefined);
assert.equal(instances.at(-1).config.maxBufferLength, 6);
const elementCount = elements.length;
player.activate(103, 0);
player.play(103);
assert.equal(original.removed, true);
assert.equal(prepared.removed, undefined);
assert.equal(instances.at(-1).config.maxBufferLength, 30);
assert.equal(elements.length, elementCount);
player.unload(103);
// A confirmed successor starts in the ended callback even before the app
// acknowledges the boundary. An unconfirmed successor remains paused.
const beforeGapless = events.length;
for (const armed of [false, true]) {
  player.load(104);
  player.play(104);
  const ending = elements.at(-1);
  player.load(105, null, 0, true);
  const next = elements.at(-1);
  next.paused = true;
  next.readyState = 4;
  player.arm(105, armed ? 104 : 0);
  ending.ended = true;
  ending.handlers.ended();
  assert.equal(next.paused, !armed);
  player.activate(105, 0);
  player.play(105);
  assert.equal(next.paused, false);
  assert.equal(timers.size, 0);
  player.unload(105);
}
events.splice(beforeGapless);
// An already buffered album successor stays paused at sample zero during
// the outgoing tail, and starts on the first natural two-element boundary
// notification. No speculative play/pause/rewind, overlap, or intro replay.
async function checkPreparedAlbumBoundary() {
  const count = events.length;
  player.load(110);
  player.play(110);
  const old = elements.at(-1);
  old.playbackRate = 1;
  player.load(111, null, 0, true);
  const next = elements.at(-1);
  next.paused = true;
  next.readyState = 4;
  let starts = 0, rewinds = 0, at = 0;
  Object.defineProperty(next, 'currentTime', {
    get() { return at; },
    set(pos) { if (pos === 0) rewinds++; at = pos; },
  });
  const playNext = next.play.bind(next);
  next.play = () => { starts++; return playNext(); };
  player.arm(111, 110);
  old.currentTime = 249.6;
  old.handlers.timeupdate();
  old.currentTime = 249.72;
  for (const [id, timer] of timers) { timers.delete(id); timer(); }
  await Promise.resolve();
  assert.equal(starts, 0, 'standby entered playback before the outgoing audio ended');
  assert.equal(rewinds, 0, 'standby sought before the boundary');
  old.currentTime = old.duration;
  old.ended = old.paused = true;
  old.handlers.timeupdate();
  assert.equal(starts, 1, 'did not use the first finished-media notification');
  assert.equal(next.currentTime, 0, 'initial successor position is not zero');
  next.handlers.playing();
  at = 0.036; // playback advanced naturally while the app adopted the element
  old.handlers.ended();
  player.activate(111, 0);
  player.play(111);
  assert.equal(starts, 1, 'activation restarted an already-playing successor');
  assert.equal(next.currentTime, 0.036, 'activation replayed the intro');
  assert.equal(rewinds, 0);
  assert.equal(events.slice(count).filter(e => e.gen === 110 && e.type === 'ended').length, 1);
  player.unload(111);
  assert.equal(timers.size, 0);
  assert.equal(intervals.size, 0);
  events.splice(count);

  // The missing-ended fallback uses the same prepared handoff rather than
  // waiting for an additional command to start the buffered next track.
  player.load(112);
  player.play(112);
  const stalled = elements.at(-1);
  stalled.handlers.playing();
  player.load(113, null, 0, true);
  const buffered = elements.at(-1);
  buffered.paused = true;
  buffered.readyState = 4;
  player.arm(113, 112);
  stalled.currentTime = 249.9;
  for (let i = 0; i < 4; i++) {
    for (const poll of [...intervals.values()]) poll();
    assert.equal(buffered.paused, true);
  }
  for (const poll of [...intervals.values()]) poll();
  assert.equal(stalled.paused, true, 'stalled outgoing element remained live');
  assert.equal(buffered.paused, false, 'missing-ended recovery failed to start the prepared track');
  stalled.handlers.pause();
  assert.equal(buffered.paused, false, 'internal pause cancelled the boundary');
  assert.equal(events.slice(count).filter(e => e.gen === 112 && e.type === 'system-pause').length, 0);
  player.activate(113, 0);
  player.play(113);
  player.unload(113);
  assert.equal(timers.size, 0);
  assert.equal(intervals.size, 0);
  events.splice(count);
}
// WebKit pauses and plays the element itself for the system (the media
// keys, Control Center, apps such as Mami): the page tells Vinyl, with how
// many times Vinyl had asked, and loads again what a long pause stopped.
// Vinyl's own pause, and the one at the end, are Vinyl's.
player.load(7);
const sys = elements.at(-1);
const sysHls = instances.at(-1);
// WebKit forgot the actions the page took while no element played, and
// offered the system 15-second skips instead of the next track (#30): each
// element takes them as it plays.
session.made = 0;
sys.handlers.playing();
assert.equal(session.made, elements.length);
const reported = () => events.filter(event => event.gen === 7 && event.type.startsWith('system-')).map(event => event.type + '@' + event.seq);
player.play(7, 1);
sys.paused = true;
sys.handlers.pause();
assert.deepEqual(reported(), ['system-pause@1']);
assert.equal(timers.size, 1);
const resting = [...timers.values()][0];
timers.clear();
resting();
assert.equal(sysHls.stopped, true);
sys.currentTime = 40;
sys.paused = false;
sys.handlers.play();
assert.deepEqual(reported(), ['system-pause@1', 'system-play@1']);
assert.deepEqual(sysHls.starts, [40]);
player.pause(7, 2);
sys.handlers.pause();
player.play(7, 3);
sys.handlers.play();
sys.ended = true;
sys.paused = true;
sys.handlers.pause();
assert.deepEqual(reported(), ['system-pause@1', 'system-play@1']);
// The skips it passes the page skip.
session.handlers.nexttrack();
session.handlers.previoustrack();
assert.deepEqual(reported(), ['system-pause@1', 'system-play@1', 'system-next@0', 'system-previous@0']);
// The system's progress bar seeks where it asks.
session.handlers.seekto({ action: 'seekto', seekTime: 42.5 });
assert.deepEqual(events.at(-1), { gen: 7, type: 'system-seek', t: 42.5, msg: '', seq: 0 });
player.unload(7);
// WebKit pauses an element taken out of the page: that is not the system's.
sys.ended = false;
sys.handlers.pause();
assert.equal(reported().length, 5);
assert.equal(timers.size, 0);
session.handlers.nexttrack();
assert.equal(events.filter(event => event.type === 'system-next').length, 1);

async function checkEndings() {
  await checkPreparedAlbumBoundary();
  // A fully buffered tail that stops advancing used to wait forever for ended.
  player.load(3);
  player.play(3);
  const audio = instances.at(-1).audio;
  const tick = () => { for (const fn of intervals.values()) fn(); };
  const ended = () => events.filter(event => (event.gen === 3 || event.gen === 4) && event.type === 'ended');
  audio.handlers.playing();
  audio.currentTime = 249.9;
  tick();
  for (let count = 0; count < 3; count++) tick();
  assert.equal(ended().length, 0);
  tick();
  assert.equal(ended().length, 1);
  assert.equal(ended()[0].msg, 'tail stalled');
  audio.handlers.ended();
  tick();
  assert.equal(ended().length, 1);
  await new Promise(setImmediate);

  // A repeat uses a new sequence; failed delivery retries the same sequence.
  player.seek(3, 0);
  rejectEnd = true;
  audio.handlers.ended();
  await new Promise(setImmediate);
  assert.equal(timers.size, 1);
  const retry = [...timers.values()][0];
  timers.clear();
  rejectEnd = false;
  await retry();
  assert.equal(ended().length, 3);
  assert.deepEqual(ended().map(event => event.seq), [1, 2, 2]);
  player.unload(3);
  assert.equal(intervals.size, 0);
  await retry();
  assert.equal(ended().length, 3);

  // Pauses, seeks, incomplete buffers and stalls away from the tail must not skip.
  for (const mode of ['pause', 'seek', 'buffer', 'middle', 'moving', 'unheard']) {
    player.load(4);
    player.play(4);
    const current = instances.at(-1).audio;
    current.currentTime = 249.9;
    if (mode !== 'unheard') current.handlers.playing();
    if (mode === 'pause') player.pause(4);
    if (mode === 'seek') current.seeking = true;
    if (mode === 'buffer') current.buffered.end = () => 249.5;
    if (mode === 'middle') current.currentTime = 100;
    if (mode === 'moving') current.currentTime = 249.76;
    for (let count = 0; count < 6; count++) {
      if (mode === 'moving') current.currentTime += 0.01;
      tick();
    }
    assert.equal(ended().length, 3, mode);
    player.unload(4);
  }
  assert.equal(timers.size, 0);
  assert.equal(intervals.size, 0);

  // A file, an episode's where its podcast keeps it, plays as it is: the
  // element loads it, no hls.js, and it says how long it is once loaded.
  const made = instances.length;
  player.load(5, 'file');
  const file = elements.at(-1);
  assert.equal(instances.length, made);
  assert.equal(file.src, '/m/5/0');
  file.duration = 754.5;
  file.handlers.loadedmetadata();
  assert.deepEqual(events.filter(event => event.gen === 5 && event.type === 'duration').map(event => event.t), [754.5]);
  player.play(5);
  assert.equal(file.paused, false);
  player.unload(5);
  assert.equal(file.removed, true);
  assert.equal(file.src, undefined);
  // A song's manifest said already.
  player.load(6);
  elements.at(-1).handlers.loadedmetadata();
  assert.equal(events.filter(event => event.gen === 6 && event.type === 'duration').length, 0);
  player.unload(6);
  assert.equal(intervals.size, 0);
  // The old song stays audible while the new one buffers. The overlap uses
  // only the time left once the new one plays; pausing ends it immediately.
  for (const mode of ['playing', 'ended', 'pause']) {
    player.load(8);
    const outgoing = elements.at(-1);
    player.play(8);
    outgoing.currentTime = 244;
    player.leave(8);
    player.load(9, null, 6);
    const incoming = elements.at(-1);
    player.play(9);
    now += 4000;
    outgoing.currentTime = 248;
    tick();
    assert.equal(outgoing.volume, 1, 'the next song is still buffering');
    assert.equal(incoming.volume, 0);
    if (mode === 'ended') outgoing.handlers.ended();
    if (mode === 'pause') player.pause(9);
    incoming.handlers.playing();
    if (mode === 'playing') {
      now += 1000;
      tick();
      assert.ok(Math.abs(incoming.volume - Math.SQRT1_2) < 1e-9);
      assert.ok(Math.abs(outgoing.volume - Math.SQRT1_2) < 1e-9);
      now += 1000;
      tick();
    }
    assert.equal(incoming.volume, 1, mode);
    assert.equal(outgoing.removed, true, mode);
    player.unload(9);
    assert.equal(intervals.size, 0);
  }
  console.log('player lifecycle, ending and crossfade JS tests passed');
}
// The equalizer turns the sound down by its curve's highest point, which
// bands boosted side by side raise past either one, so a boost doesn't clip:
// once it fed the filters at full level and every boost broke up. Cuts alone,
// or turning it off, leave the level as it was; the chain ends in a limiter.
function checkEqualizer() {
  const nodes = [];
  const node = (kind, params) => {
    const n = { kind, outs: [], connect(to) { this.outs.push(to); }, disconnect() {} };
    for (const p of params) n[p] = { value: 0, setTargetAtTime(v) { this.value = v; } };
    nodes.push(n);
    return n;
  };
  context.AudioContext = class {
    constructor() { this.currentTime = 0; this.destination = node('destination', []); }
    resume() {}
    createGain() { const g = node('gain', ['gain']); g.gain.value = 1; return g; }
    createDynamicsCompressor() { return node('limiter', ['threshold', 'knee', 'ratio', 'attack', 'release']); }
    // A band boosts by its gain within half an octave of its frequency, a
    // shelf everything past it, and the two lowest overlap.
    createBiquadFilter() {
      const b = node('biquad', ['frequency', 'gain']);
      b.getFrequencyResponse = (hz, mag) => {
        const f = b.frequency.value;
        hz.forEach((h, k) => {
          const on = b.type === 'lowshelf' ? h < f * 2 : b.type === 'highshelf' ? h > f / 1.41 : h > f / 1.41 && h < f * 1.41;
          mag[k] = on ? Math.pow(10, b.gain.value / 20) : 1;
        });
      };
      return b;
    }
    createMediaElementSource(a) { return node('source', []); }
  };
  player.eq([5, 7, 0, 0, 0, -3]);
  const pre = nodes.find(n => n.kind === 'gain');
  assert.ok(Math.abs(pre.gain.value - Math.pow(10, -12 / 20)) < 1e-6, 'down by 5 + 7 dB where they overlap');
  const chain = [pre];
  while (chain.at(-1).outs.length && chain.length < 10) chain.push(chain.at(-1).outs[0]);
  assert.deepEqual(chain.slice(-2).map(n => n.kind), ['limiter', 'destination']);
  player.eq([-6, -3, 0, 0, 0, 0]);
  assert.equal(pre.gain.value, 1);
  player.eq([0, 0, 0, 12, 0, 0]);
  assert.ok(Math.abs(pre.gain.value - Math.pow(10, -12 / 20)) < 1e-6);
  player.eq(null);
  assert.equal(pre.gain.value, 1);
  assert.ok(nodes.filter(n => n.kind === 'biquad' && n.outs.length).every(b => b.gain.value === 0));
  console.log('equalizer headroom JS tests passed');
}
function checkBoundaryCancellation() {
  const count = events.length;
  for (const reason of ['seek', 'unadopted']) {
    player.load(201);
    player.play(201);
    const outgoing = elements.at(-1);
    outgoing.playbackRate = 1;
    outgoing.currentTime = 249.72;
    player.load(202, null, 0, true);
    const next = elements.at(-1);
    next.paused = true;
    next.readyState = 4;
    player.arm(202, 201);
    assert.equal(next.paused, true);
    assert.equal(outgoing.volume, 1, 'preparation does not fade the outgoing track');
    outgoing.ended = true;
    outgoing.handlers.ended();
    assert.equal(next.paused, false);
    assert.equal(next.currentTime, 0);
    assert.equal(next.volume, 1, 'the opening uses the listener volume');
    next.currentTime = 0.05;
    if (reason === 'seek') {
      player.seek(201, 60);
    } else {
      // The old element already ended; disarm while the controller decides
      // what replaces it. Unadopted audio must still expire.
      player.arm(202, 0);
      assert.equal(next.paused, false, 'disarm cut a possible pending adoption');
      for (const [id, timer] of timers) { timers.delete(id); timer(); }
    }
    assert.equal(next.paused, true, reason);
    assert.equal(next.currentTime, 0, reason);
    player.unload(202);
    player.unload(201);
    assert.equal(timers.size, 0);
  }
  events.splice(count);
}
checkEndings().then(checkBoundaryCancellation).then(checkEqualizer).catch(error => { console.error(error); process.exitCode = 1; });

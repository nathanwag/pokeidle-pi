// Os limites de quadros e de sprites do PokeIdle Deck (AccountPane.cs: FrameLimitScript e SpriteLimitScript, licença
// MIT, ver LICENSE-PokeIdleDeck), com os valores do deck.json do PC: 15 quadros/s e sprites a cada 660 ms.
window.__deckFps = 15;
window.__deckSpriteMs = 660;

(() => {
  if (window !== window.top || window.__deckFrameLimit) return;
  window.__deckFrameLimit = true; window.__deckFrames = 0;
  const raf = window.requestAnimationFrame.bind(window), caf = window.cancelAnimationFrame.bind(window);
  const pending = new Map(); let next = 1, due = 0, last = -1;
  const limit = () => { const fps = +window.__deckFps || 0; return fps > 0 && fps < 60 ? fps : 0; };
  const frame = (id, cb) => raf(t => {
    if (!pending.delete(id)) return;
    const fps = limit(); if (fps && t !== last) { last = t; due = performance.now() + 1000 / fps - 8; }
    window.__deckFrames++; cb(t);
  });
  window.requestAnimationFrame = cb => {
    const id = next++, entry = {}; pending.set(id, entry);
    const wait = limit() ? due - performance.now() : 0;
    if (wait > 1) entry.timer = setTimeout(() => { if (pending.has(id)) entry.frame = frame(id, cb); }, wait);
    else entry.frame = frame(id, cb);
    return id;
  };
  window.cancelAnimationFrame = id => {
    const entry = pending.get(id); if (!entry) return;
    pending.delete(id); clearTimeout(entry.timer); if (entry.frame) caf(entry.frame);
  };
})();

(() => {
  if (window !== window.top || window.__deckSpriteLimit) return;
  window.__deckSpriteLimit = true; window.__deckSpriteTicks = 0;
  const si = window.setInterval.bind(window);
  const pick = () => Math.max(220, +window.__deckSpriteMs || 220);
  window.setInterval = function (fn, ms, ...rest) {
    if (ms !== 220 || typeof fn !== 'function') return si(fn, ms, ...rest);
    const every = pick(); let last = 0;
    return si(function () {
      const want = pick();
      if (want > every + 5) { const now = performance.now(); if (now - last < want - 5) return; last = now; }
      window.__deckSpriteTicks++;
      return fn.apply(this, arguments);
    }, every, ...rest);
  };
})();

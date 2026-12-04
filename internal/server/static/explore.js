// The map of a board, drawn. The page has every map that can be looked back
// to as data (see drawing in explore_drawing.go), so nothing is worked out
// here that the server works out: this file only places, draws, and moves
// things. It has two parts. The first computes, knows nothing of the page,
// and is given the widths of texts; the second draws.
'use strict';

// == Computing ==
const explore = (() => {
  const GAP = 56, AIR = 15, DOT = 8, LINE = 19, MOST = 8, BUDGET = 24;
  const FONT = {stage: '700 20px', sentence: '400 14px', title: '500 15px', words: '400 13px', finding: '400 13.5px', sw: '600 13px', more: '500 13px', fork: '600 13px'};

  // ---- The maps of the data ----

  // lists are the numbers of the things of map i.
  function lists(data, i) {
    const l = {stages: [], steps: [], findings: [], waiting: []};
    for (let t = 0; t <= i; t++) {
      for (const name of Object.keys(l)) {
        for (const s of data.times[t][name] || []) l[name].splice(s[0], s[1], ...s.slice(2));
      }
    }
    return l;
  }

  const text = pieces => pieces.map(p => p.t).join('');
  const bySide = n => n.kids.filter(k => !k.way);

  // model is map i, as things that know each other.
  function model(data, i) {
    const time = data.times[i], l = lists(data, i);
    const types = new Map(data.types.map((t, n) => [t.id, {...t, n}]));
    const typeOf = id => types.get(id) || {id, name: id, color: 'gray', shape: 'circle', role: '', n: 99};
    const byType = (a, b) => typeOf(a.type).n - typeOf(b.type).n || a.post - b.post;
    const G = {time, at: time.at, types, typeOf, stages: [], steps: new Map(), findings: [], waiting: null};
    for (const k of l.steps) {
      const s = data.steps[k];
      G.steps.set(s.id, {key: 'n' + s.id, kind: 'step', id: s.id, now: s.id === time.now, title: s.title, text: s.text, pending: !!s.pending, named: !!s.named, types: s.types,
        way: !!s.way, posts: s.posts, up: null, kids: [], joins: [], findings: [], stage: null, words: s.words, relations: s.relations, origins: s.origins, leads: [], back: [], on: s.on || 0, joinIDs: s.joins, pills: []});
    }
    for (const n of G.steps.values()) {
      n.up = G.steps.get(n.on) || null;
      if (n.up) n.up.kids.push(n);
      for (const [id, post] of n.origins) if (G.steps.get(id)) G.steps.get(id).leads.push([n, post]);
      for (const r of n.relations) if (G.steps.get(r.step)) G.steps.get(r.step).back.push([n, r]);
    }
    for (const n of G.steps.values()) {
      n.joins = n.joinIDs.map(id => G.steps.get(id)).filter(f => f && n.up && f.up === n.up.up && f.up);
      for (const f of n.joins) {
        const ks = f.up.kids;
        ks.splice(ks.indexOf(f), 1);
        ks.splice(ks.indexOf(n.up) + 1, 0, f);
      }
    }
    const things = new Map();
    for (const k of new Set([...l.findings, ...l.waiting])) {
      const f = data.findings[k];
      const at = G.steps.get(f.step) || null;
      const o = {key: 'f' + k, kind: 'finding', type: f.type, name: f.name, text: f.text, post: f.post, at};
      things.set(k, o);
      if (l.findings.includes(k)) {
        G.findings.push(o);
        if (at) at.findings.push(o);
      }
    }
    for (const n of G.steps.values()) n.findings.sort(byType);
    for (const k of l.stages) {
      const s = data.stages[k];
      const m = {key: 'm' + s.id, kind: 'stage', id: s.id, name: s.name || s.id || 'Without a stage', pending: !!s.pending, sentence: s.pending ? 'Not known yet' : text(s.text), text: s.text,
        way: s.way.map(id => G.steps.get(id)).filter(Boolean), off: s.off.map(id => G.steps.get(id)).filter(Boolean), now: false, main: !!s.main, from: s.from || null, forks: []};
      m.roots = [...m.way.filter(n => !n.up), ...m.off];
      const own = n => { n.stage = m; n.kids.forEach(own); };
      m.roots.forEach(own);
      G.stages.push(m);
    }
    // A stage off the main line is a fork of the one that it goes on from.
    // While that one is open, the fork is a button that hangs on the step
    // that it goes on from, after what hangs there.
    for (const m of G.stages) {
      const p = m.from && G.stages.find(x => x.id === m.from.stage);
      if (!p || m.main) continue;
      m.up = p;
      p.forks.push(m);
      m.pill = {key: 'k' + m.id, kind: 'more', fork: m, of: G.steps.get(m.from.step) || null, name: m.name, leaves: []};
      if (m.pill.of) m.pill.of.pills.push(m.pill);
    }
    G.main = G.stages.filter(m => !m.up);
    const last = G.main.at(-1);
    if (last && l.waiting.length) {
      const w = G.waiting = {key: 'waiting', kind: 'step', id: 0, title: 'Waiting', text: [], types: [], way: false, up: null, kids: [], joins: [], posts: [], words: [], relations: [], origins: [], leads: [], back: [], stage: last, size: 1, pending: false, pills: []};
      w.findings = l.waiting.map(k => things.get(k)).map(f => ({...f, key: 'w' + f.key, again: f, at: w}));
      w.leaves = w.findings;
      last.roots.push(w);
    }
    for (const m of G.stages) {
      m.leaves = [...m.roots.flatMap(function all(n) { return [...n.findings.filter(() => n !== G.waiting), ...n.kids.flatMap(all)]; })].sort(byType);
      if (m === last && G.waiting) m.leaves = [...m.leaves, ...G.waiting.findings];
      m.now = m.roots.some(function has(n) { return n.id === time.now || n.kids.some(has); }) && time.now > 0;
      // A fork that is also being done says so at the end of its way.
      m.alive = !!m.up && m.way.length > 0 && m.way.at(-1).words.some(w => w.p === 'also being done');
    }
    // A fork's button has the findings of the fork, and of its own forks,
    // which aren't drawn while it is there; a step has those of the buttons
    // that hang on it, as they are folded with it.
    const forkLeaves = m => m.pill.leaves = [...m.leaves, ...m.forks.flatMap(forkLeaves)].sort(byType);
    G.main.forEach(m => m.forks.forEach(forkLeaves));
    const measure = n => { n.size = 1 + n.kids.reduce((s, k) => s + measure(k), 0); n.leaves = [...n.findings, ...n.kids.flatMap(k => k.leaves), ...n.pills.flatMap(p => p.leaves)].sort(byType); return n.size; };
    for (const m of G.stages) m.roots.forEach(n => n !== G.waiting && measure(n));
    caption(G);
    return G;
  }

  // caption gives each step its words: what the lines can't show.
  function caption(G) {
    const heads = new Map();
    const head = n => n.title.split('：')[0];
    for (const n of G.steps.values()) heads.set(head(n), (heads.get(head(n)) || 0) + 1);
    const short = n => { const h = head(n); return h !== n.title && (heads.get(h) === 1 || h.length > 3) ? h : n.title; };
    for (const n of [...G.steps.values(), ...(G.waiting ? [G.waiting] : [])]) {
      n.cap = n.words.map(w => {
        const named = (w.s || []).map(id => G.steps.get(id)).filter(Boolean).map(short);
        const more = named.length > 2 ? ` and ${named.length - 2} more` : '';
        return w.p + (named.length ? ' ' + named.slice(0, 2).join(', ') + more : '') + (w.at ? ` at #${w.at}` : '');
      });
    }
  }

  // ---- What is open: the state that clicks change ----

  const start = () => ({open: '', shown: [], folded: [], wide: []});
  const flip = (list, key) => list.includes(key) ? list.filter(k => k !== key) : [...list, key];

  // firstLook folds what is farthest from the main line in a large stage.
  function firstLook(m) {
    const folded = [];
    let n = m.way.length + m.off.length, level = [...m.way, ...m.off];
    while (level.length) {
      const next = [];
      for (const x of level) {
        const ks = bySide(x), c = Math.min(ks.length, MOST);
        if (!c) continue;
        if (n + c > BUDGET) folded.push(x.key);
        else { n += c; next.push(...ks); }
      }
      level = next;
    }
    return folded;
  }

  // press is the state after a click on the thing o, which a second one takes
  // back. Things with other effects, and those without, leave it as it is.
  function press(state, o) {
    switch (o.kind) {
      case 'stage': return state.open === o.key ? start() : {...start(), open: o.key, folded: firstLook(o)};
      case 'sw': return {...state, folded: flip(state.folded, o.of.key)};
      case 'more': return o.fork ? press(state, o.fork) : {...state, wide: flip(state.wide, o.of.key)};
      case 'step': return {...state, shown: flip(state.shown, o.key)};
    }
    return state;
  }

  // reveal is the state in which the step n is there, and its findings if
  // shown is true.
  function reveal(state, n, shown) {
    let s = state.open === n.stage.key ? state : {...start(), open: n.stage.key, folded: firstLook(n.stage)};
    for (let p = n.up; p; p = p.up) {
      s = {...s, folded: s.folded.filter(k => k !== p.key)};
      if (bySide(p).length > MOST + 1 && !s.wide.includes(p.key)) s = {...s, wide: [...s.wide, p.key]};
    }
    return shown && !s.shown.includes(n.key) ? {...s, shown: [...s.shown, n.key]} : s;
  }

  // find is what has all the words, steps before findings.
  function find(G, words) {
    const all = words.toLowerCase().split(/\s+/).filter(Boolean);
    if (!all.length) return [];
    const has = (...t) => { const s = t.join('\n').toLowerCase(); return all.every(w => s.includes(w)); };
    return [...[...G.steps.values()].filter(n => has(n.title, text(n.text))), ...G.findings.filter(f => has(f.name, text(f.text)))];
  }

  // ---- Where everything goes ----

  const cutter = typeof Intl === 'object' && Intl.Segmenter ? new Intl.Segmenter('zh', {granularity: 'word'}) : null;

  function piecesOf(t) {
    const ps = cutter ? [...cutter.segment(t)].map(x => x.segment) : t.match(/[\x21-\x7e]+|\s+|[^\x21-\x7e\s]/g) || [t];
    const out = [];
    for (const x of ps) {
      if (out.length && /^[\s：，、。；！？）”,.;:!?)]/.test(x)) out[out.length - 1] += x;
      else out.push(x);
    }
    return out;
  }

  // wrap breaks s into at most rows lines no wider than most, at a colon
  // first, since what follows it is what came of it, else between words, in
  // lines of like length.
  function wrap(width, s, font, most, rows) {
    if (width(s, font) <= most) return [s];
    const fill = (t, m) => {
      const ls = [''];
      for (const x of piecesOf(t)) {
        if (ls.at(-1) && width((ls.at(-1) + x).trimEnd(), font) > m) ls.push('');
        ls[ls.length - 1] += x;
      }
      return ls.map(x => x.trim());
    };
    const even = t => {
      const n = fill(t, most).length;
      let m = most;
      if (n > 1) while (m > 40 && fill(t, m - 6).length === n && Math.max(...fill(t, m - 6).map(x => width(x, font))) < m) m -= 6;
      return fill(t, m);
    };
    const i = s.indexOf('：');
    const ls = i > 0 && i < s.length - 1 ? [...even(s.slice(0, i + 1)), ...even(s.slice(i + 1))] : even(s);
    return ls.length > rows ? [...ls.slice(0, rows - 1), cut(width, ls.slice(rows - 1).join(' '), font, most)] : ls;
  }

  // cut is s, shortened to at most most with an ellipsis.
  function cut(width, s, font, most) {
    if (width(s, font) <= most) return s;
    let t = s;
    while (t.length > 1 && width(t + '…', font) > most) t = t.slice(0, -1);
    return t.trimEnd() + '…';
  }

  // sizes of a step, a stage, or another thing. A step's words are on the
  // main line above it, on a side branch to the right of it and below.
  function size(width, o) {
    if (o.sized) return o;
    o.sized = true;
    if (o.kind === 'step') {
      const most = o.way ? 136 : 190;
      o.ls = wrap(width, o.title, FONT.title, most, 3);
      o.w1 = width(o.ls[0], FONT.title);
      o.lw = Math.max(...o.ls.map(x => width(x, FONT.title)));
      o.cs = o.cap.flatMap(c => wrap(width, c, FONT.words, o.way ? 136 : Math.max(bySide(o).length ? 132 : 260, o.lw), 2));
      o.cw = Math.max(0, ...o.cs.map(x => width(x, FONT.words)));
      const dots = o.findings.length ? 1 : 0, n = o.ls.length;
      if (o.way) {
        const t = -22 - dots * 13, c = t - (n - 1) * LINE - 22;
        o.ly = o.ls.map((_, i) => t - (n - 1 - i) * LINE);
        o.cy = o.cs.map((_, i) => c - (o.cs.length - 1 - i) * 17);
        o.top = -c + o.cs.length * 17 + 4;
        o.low = 14;
      } else {
        const c = 5 + (n - 1) * LINE + 19;
        o.ly = o.ls.map((_, i) => 5 + i * LINE);
        o.cy = o.cs.map((_, i) => c + i * 17);
        o.low = o.cs.length ? c + (o.cs.length - 1) * 17 + 4 : 9 + (n - 1) * LINE;
        o.top = 14;
      }
    } else if (o.kind === 'stage') {
      o.ls = wrap(width, o.name, FONT.stage, 240, 2);
      o.cs = o.sentence ? wrap(width, o.sentence, FONT.sentence, 240, 3) : [];
      o.w = Math.max(...o.ls.map(x => width(x, FONT.stage)), ...o.cs.map(x => width(x, FONT.sentence)), 0);
      o.cy = o.cs.map((_, i) => -30 - (o.cs.length - 1 - i) * 18);
      const base = o.cs.length ? -54 - (o.cs.length - 1) * 18 : -30;
      o.ly = o.ls.map((_, i) => base - (o.ls.length - 1 - i) * 24);
      o.top = Math.max(76, 24 - o.ly[0]);
    } else if (o.fork) {
      o.name = cut(width, o.fork.name, FONT.fork, 240);
      o.w = width(o.name, FONT.fork);
    } else {
      o.w = width(o.name, FONT[o.kind]);
    }
    return o;
  }

  const radius = n => n ? 4 + 8.4 * Math.sqrt(n) : 0;
  const rowWidth = (n, down = 1) => Math.ceil(n / down) * DOT;
  const after = n => bySide(n).reduce((s, k) => s + k.size, 0);
  const under = n => [...bySide(n), ...n.pills].flatMap(k => k.leaves);
  // marksOf are the findings that a step shows: one that says so if it has
  // none.
  const marksOf = n => n.findings.length ? n.findings : [n.none ||= {key: 'none' + n.key, kind: 'finding', type: '', name: 'No findings yet', text: [], post: n.id, at: n, empty: true}];

  // arrange is where everything goes, with what each thing looks like. The
  // main line runs through the steps that led to now; what was tried besides
  // hangs below the step that it came out of.
  function arrange(G, state, width) {
    const items = [], boxes = new Map(), things = new Map();
    const shown = new Set(state.shown), folded = new Set(state.folded), wide = new Set(state.wide);
    const set = (o, x, y, a, l, r) => {
      size(width, o);
      const it = {key: o.key, kind: o.kind, o, x, y, a, l, r: r || 0, pb: null, via: null, joins: []};
      items.push(it);
      things.set(o.key, it);
      return it;
    };
    const bud = (fs, cx, cy) => fs.forEach((f, i) => { const r = 8.4 * Math.sqrt(i + .5), a = i * 2.39996; set(f, cx + r * Math.cos(a), cy + r * Math.sin(a), 1, 0, 3.8); });
    const row = (fs, x, y, down = 1) => fs.forEach((f, i) => set(f, x + Math.floor(i / down) * DOT, y + (i % down - (down - 1) / 2) * DOT, 1, 0, 2.7));
    // hide is a folded part at x, y: what it has is there as dots, unless they are drawn elsewhere.
    const hide = (n, x, y) => { set(n, x, y, 0, 0); n.kids.forEach(k => hide(k, x, y)); };
    const sz = o => size(width, o);
    const downOf = n => n.way ? (shown.has(n.key) ? 30 + marksOf(n).length * 26 : 14) : n.low + (shown.has(n.key) ? 8 + marksOf(n).length * 26 : n.findings.length ? 15 : 0);
    const wideOf = o => {
      sz(o);
      if (o.fork) return o.w + 38 + (o.leaves.length ? 10 + rowWidth(o.leaves.length, 3) : 0);
      if (o.kind === 'more') return o.w + 28 + (o.leaves.length ? 10 + rowWidth(o.leaves.length, 3) : 0);
      const is = shown.has(o.key), x = o.way ? -7 : 15;
      return Math.max(x + o.lw, x + o.cw, is ? x + (o.way ? o.lw + 25 : o.w1 + 28) : x + rowWidth(o.findings.length), is ? 36 + Math.max(...marksOf(o).map(f => width(f.name, FONT.finding))) : 0);
    };

    // branch places side branches of one step, or loose ones, from their own
    // left end; several that part below one step stay apart.
    function branch(ns, of) {
      const all = [], where = new Map();
      const tree = (n, parent) => { sz(n); const it = {o: n, parent, kids: []}; all.push(it); where.set(n, it); return folded.has(n.key) ? it : kids(it, n, bySide(n)); };
      const kids = (it, n, ks) => {
        const many = ks.length > MOST + 1, first = many && !wide.has(n.key) ? ks.slice(0, MOST) : ks;
        for (const k of first) it.kids.push(tree(k, it));
        if (many) it.kids.push(more(n, ks, it));
        // The buttons of the forks that go on from n hang on it after that.
        for (const o of n.pills || []) { sz(o); const p = {o, parent: it, kids: []}; all.push(p); it.kids.push(p); }
        return it;
      };
      const more = (n, ks, parent) => {
        const rest = ks.slice(MOST), is = wide.has(n.key);
        const p = {o: {key: 'more' + n.key, kind: 'more', of: n, rest, name: is ? `Show fewer` : `${rest.length} more`, leaves: is ? [] : rest.flatMap(r => r.leaves), closed: !is}, parent, kids: []};
        sz(p.o);
        all.push(p);
        return p;
      };
      const it = kids({o: null, kids: []}, of || {key: '-'}, ns);
      for (const i of all) i.parent = i.parent && i.parent.o ? i.parent : null;
      const X = i => {
        if (i.x !== undefined) return i.x;
        let x = i.parent ? X(i.parent) + wideOf(i.parent.o) + GAP : 0;
        for (const f of i.o.joins || []) { const w = where.get(f); if (w) x = Math.max(x, X(w) + wideOf(w.o) + GAP); }
        return i.x = x;
      };
      all.forEach(X);
      const move = (i, d) => { i.y += d; i.bot += d; i.kids.forEach(k => move(k, d)); };
      const put = (i, top) => {
        const more = i.o.kind === 'more', u = more ? 20 : i.o.top, d = more ? 20 : downOf(i.o);
        if (!i.kids.length) { i.y = top + u; return i.bot = i.y + d + AIR; }
        let t = top;
        for (const k of i.kids) t = put(k, t);
        i.y = (i.kids[0].y + i.kids.at(-1).y) / 2;
        const s = top + u - i.y;
        if (s > 0) { i.kids.forEach(k => move(k, s)); t += s; i.y += s; }
        return i.bot = Math.max(t, i.y + d + AIR);
      };
      const ends = i => Math.max(i.x + wideOf(i.o) + (i.o.kids && folded.has(i.o.key) && bySide(i.o).length ? GAP + 52 + rowWidth(under(i.o).length, 3) : 0), ...i.kids.map(ends));
      return it.kids.map(r => ({r, h: put(r, 0), w: ends(r)}));
    }

    // toggle is the switch of a step that others hang on.
    function toggle(o, x, y) {
      const closed = folded.has(o.key), n = after(o);
      const s = {key: 's' + o.key, kind: 'sw', of: o, closed, count: n, name: closed ? '+' + n : '−', leaves: under(o), one: bySide(o).length === 1};
      const it = set(s, x, y, 1, 1);
      it.pb = o.key;
      if (closed) {
        row(s.leaves, x + s.w + 22, y, 3);
        bySide(o).forEach(k => hide(k, x, y));
      }
      return s;
    }

    // place puts a branch of m at x0, y0. from is what it hangs on.
    function place(b, x0, y0, from) {
      const go = (i, parent) => {
        const o = i.o, x = x0 + i.x, y = y0 + i.y, it = set(o, x, y, 1, 1);
        it.pb = parent ? parent.key : from ? from.key : null;
        const on = parent || from;
        it.via = on && on.kind === 'step' && things.has('s' + on.key) ? 's' + on.key : null;
        if (o.fork) return row(o.leaves, x + o.w + 44, y, 3);
        if (o.kind === 'more') {
          if (o.closed) row(o.leaves, x + o.w + 34, y, 3);
          if (!wide.has(o.of.key)) o.rest.forEach(r => hide(r, x, y));
          return;
        }
        it.joins = o.joins.map(f => f.key);
        const below = y + o.low;
        if (shown.has(o.key)) marksOf(o).forEach((f, j) => { const k = set(f, x + 24, below + 20 + j * 26, 1, 1, f.empty ? 0 : 5); k.pb = o.key; });
        else row(o.findings, x + 18, below + 10);
        if (bySide(o).length) toggle(o, x + wideOf(o) + 26, y);
        i.kids.forEach(k => go(k, o));
      };
      go(b.r, null);
    }

    // grow places the open stage m, from x0 on.
    function grow(m, x0) {
      const sky = [];
      const floor = (a, z) => sky.reduce((y, s) => s[0] < z && a < s[1] ? Math.max(y, s[2]) : y, 0);
      let end = x0;
      const take = (a, z, y) => { sky.push([a, z, y]); end = Math.max(end, z); };
      let x = x0 + Math.max(120, m.w / 2 + 34);
      end = x;
      let top = Math.max(76, m.top);
      const at = new Map();
      m.way.forEach((n, i) => {
        sz(n);
        const it = set(n, x, 0, 1, 1);
        it.pb = i ? m.way[i - 1].key : m.key;
        at.set(n, x);
        top = Math.max(top, n.top);
        x += Math.max(118, wideOf(n) + 40);
      });
      const last = x;
      for (const n of [...m.way].reverse()) {
        const bx = at.get(n);
        if (shown.has(n.key)) {
          const fs = marksOf(n);
          fs.forEach((f, j) => { const k = set(f, bx + 24, 40 + j * 26, 1, 1, f.empty ? 0 : 5); k.pb = n.key; });
          take(bx - 14, bx + 40 + Math.max(...fs.map(f => width(f.name, FONT.finding))), 40 + fs.length * 26);
        } else row(n.findings, bx - 4, -18);
        const ks = bySide(n);
        if (ks.length) {
          const span = folded.has(n.key) ? 66 + width('+' + after(n), FONT.sw) + rowWidth(under(n).length, 3) : 14;
          const base = Math.max(30, floor(bx - 14, bx + span) + 14);
          const s = toggle(n, bx, base);
          take(bx - 14, bx + (folded.has(n.key) ? 40 + s.w + rowWidth(under(n).length, 3) : 14), base + 14);
          if (folded.has(n.key)) continue;
        } else if (!n.pills.length) continue;
        for (const b of branch(ks, n)) {
          const y = floor(bx - 14, bx + 44 + b.w) + AIR;
          place(b, bx + 44, y, n);
          take(bx - 14, bx + 44 + b.w + 24, y + b.h - AIR);
        }
      }
      if (G.waiting && G.waiting.stage === m) for (const b of branch([G.waiting])) {
        const y = floor(x0 - 14, x0 + 44 + b.w) + 40;
        place(b, x0 + 44, y, m);
        take(x0 - 14, x0 + 44 + b.w + 24, y + b.h - AIR);
      }
      const loose = m.off;
      if (loose.length) {
        let y = Math.max(40, ...sky.map(s => s[2])) + 2 * AIR + 10, cx = x0, low = 0;
        const right = Math.max(end, last);
        for (const b of branch(loose)) {
          if (cx > x0 && cx + b.w > right) { cx = x0; y += low; low = 0; }
          place(b, cx, y, null);
          take(cx, cx + b.w + 24, y + b.h - AIR);
          cx += b.w + GAP + 44;
          low = Math.max(low, b.h);
        }
      }
      return {top, end: Math.max(end, last - 40), bot: Math.max(60, ...sky.map(s => s[2])), low: end, last};
    }

    // lay places the stage m at x, with what it has if it is open, and
    // returns where the next one goes and its box.
    const lay = (m, x, next) => {
      sz(m);
      const open = state.open === m.key;
      const half = next ? sz(next).w / 2 : 0, x0 = x;
      let top = Math.max(76, m.top), bot, end;
      if (open) {
        const g = grow(m, x);
        ({top, bot, end} = g);
        x = Math.max(g.last + half + 10, g.low + (next ? Math.max(half, radius(next.leaves.length)) + 8 : 0));
      } else {
        for (const n of m.roots) hide(n, x, 0);
        bud(m.leaves, x, 42 + radius(m.leaves.length));
        end = x + 130;
        bot = 46 + 2 * radius(m.leaves.length);
        x += Math.max(320, (m.w + (next ? next.w : 0)) / 2 + 40);
      }
      return {x, box: {x0: x0 - 130, x1: open ? Math.max(end, next ? x + 110 : 0) : Math.max(x0 + 130, end), y0: -top - 6, y1: bot, open, top}};
    };
    let x = 0;
    G.main.forEach((m, i) => {
      const next = G.main[i + 1];
      const it = set(m, x, 0, 1, 1);
      it.prev = i ? G.main[i - 1].key : null;
      const r = lay(m, x, next);
      x = r.x;
      boxes.set(m.key, r.box);
    });
    // Each fork is on a line of its own below all that is above it, which
    // leaves the stage that it goes on from, and opens along that line.
    // While that stage is open, the fork is its button alone, and while that
    // stage isn't drawn, nor is the fork. The main line's stages are gone
    // through from its end, so that the forks of one are below those of the
    // ones after it, whose lines go down to the right of its own.
    const lanes = [];
    const visit = m => m.forks.forEach(f => { lanes.push(f); visit(f); });
    [...G.main].reverse().forEach(visit);
    for (const m of lanes) {
      const upper = things.get(m.up.key);
      if (!upper || !upper.a || state.open === m.up.key) {
        const pin = things.get(m.pill.key), on = m.pill.of && things.get(m.pill.of.key);
        const p = pin && pin.a ? pin : on || upper || {x: 0, y: 0};
        set(m, p.x, p.y, 0, 0);
        for (const n of m.roots) hide(n, p.x, p.y);
        m.leaves.forEach(f => things.has(f.key) || set(f, p.x, p.y, 0, 0));
        continue;
      }
      sz(m);
      const stem = upper.x + Math.max(17, radius(m.up.leaves.length)) + 18;
      const first = items.length, mx = stem + Math.max(m.w / 2, radius(m.leaves.length), 40) + 30;
      const it = set(m, mx, 0, 1, 1);
      it.up = m.up.key;
      it.stem = stem;
      const {box} = lay(m, mx, null);
      const under = [...boxes.values()].filter(b => b.x0 < box.x1 && box.x0 < b.x1 + 40).map(b => b.y1);
      const dy = Math.max(upper.y + 40, ...under) + 34 - box.y0;
      for (const t of items.slice(first)) t.y += dy;
      box.y0 += dy; box.y1 += dy;
      boxes.set(m.key, box);
    }
    return {items, boxes};
  }

  return {model, start, press, reveal, find, arrange, size, bySide, marksOf, after, text, MOST};
})();

// == Drawing ==
(() => {
  const $ = id => document.getElementById(id);
  const data = JSON.parse($('map-data').textContent), asked = JSON.parse($('map-asked').textContent);
  const root = $('draw'), svg = $('draw-svg'), world = $('draw-world'), links = $('draw-links'), ties = $('draw-ties'), nodes = $('draw-nodes');
  const tip = $('draw-tip'), card = $('draw-card'), lists = $('map-lists');
  const calm = matchMedia('(prefers-reduced-motion: reduce)'), roomy = matchMedia('(min-width: 900px)');
  const NS = 'http://www.w3.org/2000/svg';
  const thread = new Map(data.posts.map(p => [p.id, p]));
  const threadURL = id => `/b/${data.board}/t/${thread.has(id) ? thread.get(id).thread : id}#${id}`;

  // ---- Elements ----

  const el = (name, cls, parent, at = {}) => {
    const x = document.createElementNS(NS, name);
    if (cls) x.setAttribute('class', cls);
    for (const k in at) x.setAttribute(k, at[k]);
    parent.append(x);
    return x;
  };
  const ht = (name, cls, ...kids) => {
    const x = document.createElement(name);
    if (cls) x.className = cls;
    x.append(...kids);
    return x;
  };
  const link = (href, cls, ...kids) => { const a = ht('a', cls, ...kids); a.href = href; return a; };
  // sentence is a sentence's pieces, as text with its references as links.
  const sentence = pieces => pieces.map(p => p.to ? link(threadURL(p.to), 'ref', p.t) : p.t);
  const hue = id => { const t = G.typeOf(id); return t.color; };

  // ---- Widths, which are all that computing needs of the page ----

  const pen = document.createElement('canvas').getContext('2d');
  const face = getComputedStyle(document.body).fontFamily;
  const widths = new Map();
  const width = (s, font) => {
    const k = font + '\n' + s;
    if (!widths.has(k)) {
      pen.font = font + ' ' + face;
      widths.set(k, pen.measureText(s).width);
    }
    return widths.get(k);
  };

  // ---- What is shown ----

  const last = data.times.length - 1;
  let at = asked.at ? data.posts.findIndex(p => p.id === asked.at) : last;
  if (at < 0) at = last;
  const opened = at;
  let G = null, state = explore.start(), only = new Set(asked.types);
  const bodies = new Map();
  let boxes = new Map(), started = false, ready = false;
  let lock = null, pressed = null, drag = null, moved = false;

  const shapes = {diamond: 'M0 -9L9 0L0 9L-9 0Z', square: 'M-7 -7H7V7H-7Z'};
  const circle = r => `M${-r} 0a${r} ${r} 0 1 0 ${2 * r} 0a${r} ${r} 0 1 0 ${-2 * r} 0`;
  const put = (x, k, v) => { if (x['_' + k] !== v) { x['_' + k] = v; x.setAttribute(k, v); } };
  const f1 = v => Math.round(v * 10) / 10;
  const rows = (t, ls, x, ys) => t.replaceChildren(...ls.map((s, i) => {
    const n = document.createElementNS(NS, 'tspan');
    n.setAttribute('x', x);
    n.setAttribute('y', ys[i]);
    n.textContent = s;
    return n;
  }));

  // A thing on the screen has a body that outlives each arrangement, so that
  // it moves to where it belongs.
  function bodyOf(it) {
    let b = bodies.get(it.key);
    if (!b) {
      b = {key: it.key, kind: it.kind, x: 0, y: 0, vx: 0, vy: 0, a: 0, l: 0, r: 0, e: 0, go: 0, born: true};
      build(b);
      bodies.set(it.key, b);
    }
    b.o = it.o;
    dress(b);
    return b;
  }

  function build(b) {
    const g = b.g = el('g', '', nodes, {role: 'treeitem'}), k = b.kind;
    if (k !== 'stage') b.link = el('path', k === 'finding' ? 'lf' : '', links);
    if (k === 'stage') b.trunk = el('path', 'trunk', links);
    if (k === 'finding') { b.hit = el('rect', 'hit', g); b.dot = el('circle', 'd', g); b.label = el('text', '', g, {x: 12, y: 4.5}); }
    else if (k === 'sw') { b.hit = el('rect', 'hit', g, {x: -14, y: -14, width: 28, height: 28}); b.box = el('rect', 'b', g); b.label = el('text', '', g, {y: 4.5}); }
    else if (k === 'more') { b.box = el('rect', 'b', g, {x: -6, y: -14, height: 28, rx: 14}); b.label = el('text', '', g, {x: 8, y: 4.5}); }
    else {
      if (k === 'stage') b.pulse = el('circle', 'pulse', g, {r: 17});
      b.hit = el(k === 'stage' ? 'circle' : 'rect', 'hit', g);
      b.ring = el('path', 'ring', g);
      b.label = el('text', 't', g);
      b.cap = el('text', k === 'stage' ? 'o' : 'c', g);
      if (k === 'step') {
        b.info = el('g', 'info', g, {role: 'button', tabindex: 0, 'aria-label': 'Details'});
        el('circle', '', b.info, {r: 8.5});
        el('text', '', b.info, {y: 4}).textContent = 'i';
        b.info.addEventListener('keydown', e => { if (e.key === 'Enter' || e.key === ' ') { e.preventDefault(); e.stopPropagation(); details(b.o); } });
        b.info.addEventListener('click', e => { if (!moved) { e.stopPropagation(); tapped(e, b, true); } });
      }
    }
    g.addEventListener('click', e => { if (!moved) { e.stopPropagation(); tapped(e, b, false); } });
    g.addEventListener('keydown', e => { if (e.key === 'Enter' || e.key === ' ') { e.preventDefault(); e.stopPropagation(); pressed = null; act(b.o); } });
    g.addEventListener('focus', () => { if (g.matches(':focus-visible')) keepIn(b); });
    g.addEventListener('pointerenter', () => point(b.o));
    g.addEventListener('pointermove', e => hint(b.o, e));
    g.addEventListener('pointerleave', () => { point(null); tip.hidden = true; });
  }

  // dress gives a body its look: what doesn't move.
  function dress(b) {
    const o = b.o, k = b.kind;
    if (k === 'step') {
      rows(b.label, o.ls, o.way ? -7 : 15, o.ly);
      rows(b.cap, o.cs, o.way ? -7 : 15, o.cy);
      b.info.setAttribute('transform', o.way ? `translate(${f1(o.lw + 8)} ${-27 - (o.findings.length ? 13 : 0)})` : `translate(${f1(15 + o.w1 + 16)} 0)`);
      const s = o.types.map(t => G.typeOf(t).shape).find(t => t && t !== 'circle');
      b.ring.setAttribute('d', shapes[s] || circle(o.way ? 8 : 6.5));
      b.g.setAttribute('class', 'nd step' + (o.way ? ' way' : '') + (o.key === 'waiting' ? ' waiting' : '') + (o.id && !o.named ? ' bare' : '') + (o.pending ? ' pending' : ''));
      b.link.setAttribute('class', o.way ? 'way' + (o.stage && o.stage.up ? ' fork' : '') : 'side');
      b.g.setAttribute('aria-label', [o.title, ...o.cap].join(', '));
    } else if (k === 'stage') {
      rows(b.label, o.ls, 0, o.ly);
      rows(b.cap, o.cs, 0, o.cy);
      b.ring.setAttribute('d', circle(17));
      b.g.setAttribute('class', 'nd stage' + (o.up ? ' fork' : ''));
      b.g.setAttribute('aria-label', [o.name, o.sentence, o.alive ? 'also being done' : ''].filter(Boolean).join(', '));
    } else if (k === 'finding') {
      b.label.textContent = o.name;
      b.g.setAttribute('class', 'nd finding k-' + hue(o.type));
      b.link.setAttribute('class', 'lf k-' + hue(o.type));
      b.g.setAttribute('aria-label', o.name);
    } else if (k === 'sw') {
      const c = o.closed, w = c ? o.w + 20 : 17;
      b.label.textContent = o.name;
      b.g.setAttribute('class', 'nd sw' + (c ? ' closed' : '') + (o.one && !c ? ' one' : ''));
      for (const [n, v] of Object.entries({x: c ? -12 : -8.5, y: c ? -13 : -8.5, width: w, height: c ? 26 : 17, rx: c ? 13 : 8.5})) b.box.setAttribute(n, v);
      b.hit.setAttribute('width', Math.max(28, w));
      b.label.setAttribute('x', c ? w / 2 - 12 : 0);
      b.link.setAttribute('class', 'side');
      b.g.setAttribute('aria-label', `${c ? 'Unfold' : 'Fold'} the ${o.count} ${o.count === 1 ? 'step' : 'steps'} after ${o.of.title}`);
      b.g.setAttribute('aria-expanded', !c);
    } else {
      // A fork's button has a fork drawn before its name, not a character:
      // one that a font of the page lacks makes every layout of the texts
      // look for a font that has it, which made zooming slower.
      if (o.fork && !b.icon) b.icon = el('path', 'fork-ic', b.g, {d: 'M4 6V-6M4 1Q4 -4 12 -5'});
      b.label.setAttribute('x', o.fork ? 18 : 8);
      b.label.textContent = o.name;
      b.box.setAttribute('width', o.w + (o.fork ? 38 : 28));
      b.g.setAttribute('class', 'nd more' + (o.fork ? ' fork' + (o.fork.alive ? ' alive' : '') : ''));
      b.link.setAttribute('class', 'side');
      b.g.setAttribute('aria-label', o.fork ? [o.fork.name, 'a stage that goes on from here', o.fork.alive ? 'also being done' : ''].filter(Boolean).join(', ') : o.name);
    }
  }

  // ---- Motion: every part is a spring to its place. What rests isn't drawn again. ----

  function arrange() {
    const {items, boxes: bs} = explore.arrange(G, state, width);
    boxes = bs;
    for (const b of bodies.values()) b.used = false;
    for (const it of items) {
      const b = bodyOf(it);
      b.used = true;
      b.tx = it.x; b.ty = it.y; b.ta = it.a; b.tl = it.l; b.tr = it.r;
      b.pb = it.pb; b.via = it.via; b.joins = it.joins; b.prev = it.prev || null; b.up = it.up || null; b.stem = it.stem;
    }
    for (const b of bodies.values()) {
      if (!b.used) { b.ta = 0; b.tl = 0; b.tr = 0; b.tx ??= b.x; b.ty ??= b.y; }
      b.still = false;
    }
    for (const b of bodies.values()) {
      if (!b.born) continue;
      b.born = false;
      const from = bodies.get(b.pb) || bodies.get(b.o.at && b.o.at.key);
      const m = b.o.stage || b.o.at && b.o.at.stage;
      const home = from && !from.born ? from : !ready && m ? bodies.get(m.key) : null;
      b.x = home ? home.x : b.tx;
      b.y = home ? home.y : b.ty;
      b.vx = b.vy = 0;
      b.fresh = ready && Math.hypot(b.tx - b.x, b.ty - b.y) >= 8;
    }
  }

  function settle() {
    tip.hidden = true;
    point(null);
    arrange();
    if (calm.matches) for (const b of bodies.values()) Object.assign(b, {x: b.tx, y: b.ty, vx: 0, vy: 0, a: b.ta, l: b.tl, r: b.tr, e: endOf(b)});
    wake();
  }

  // endOf is where the line from a step goes on: after its title's first line.
  const endOf = b => b.kind === 'step' ? 15 + b.o.w1 + (state.shown.includes(b.key) ? 30 : 8) : 0;
  const dimmed = t => only.size > 0 && !only.has(t);

  function paint(b) {
    const o = b.o, off = b.a < .02;
    if (b.off !== off) {
      b.off = off;
      b.g.style.display = off ? 'none' : '';
      if (b.link) b.link.style.display = off ? 'none' : '';
      if (b.trunk) b.trunk.style.display = off ? 'none' : '';
    }
    if (off) return;
    put(b.g, 'transform', `translate(${f1(b.x)} ${f1(b.y)})`);
    // What still flies to its first place, and a finding that hasn't come to
    // its, isn't to be clicked, so that a second click meets what the first
    // one did.
    if (b.fresh && Math.hypot(b.tx - b.x, b.ty - b.y) < 8) b.fresh = false;
    const there = b.ta && !b.fresh && (b.kind !== 'finding' || b.tl && Math.hypot(b.tx - b.x, b.ty - b.y) < 8);
    b.g.style.pointerEvents = there ? '' : 'none';
    put(b.g, 'tabindex', b.ta && (b.kind !== 'finding' || b.tl) ? 0 : -1);
    const dim = b.kind === 'finding' ? (dimmed(o.type) ? .12 : 1) : b.kind === 'step' && only.size && shapeOnly() && !o.types.some(t => only.has(t)) ? .25 : 1;
    b.g.style.opacity = f1(b.a * dim * 10) / 10;
    if (b.kind === 'finding') {
      put(b.dot, 'r', f1(Math.max(1, b.r)));
      b.label.style.display = b.l < .05 ? 'none' : '';
      b.label.style.opacity = f1(b.l * 10) / 10;
      put(b.hit, 'x', -8); put(b.hit, 'y', -13); put(b.hit, 'height', 26); put(b.hit, 'width', (o.w || 0) + 26);
    } else if (b.kind !== 'more' && b.kind !== 'sw') {
      const is = b.kind === 'stage' ? state.open === o.key : state.shown.includes(o.key);
      b.g.classList.toggle('open', is);
      put(b.g, 'aria-expanded', is);
      // What is done now is shown at the way's end, or at its stage while that is closed.
      const now = !!o.now && (b.kind === 'step' || !is);
      b.g.classList.toggle('now', now);
      b.g.classList.toggle('alive', b.kind === 'stage' && !!o.alive && !is);
      if (b.pulse) b.pulse.style.display = now ? '' : 'none';
      if (b.kind === 'stage') {
        const R = is ? 0 : radius(o.leaves.length);
        put(b.hit, 'cy', R ? 20 + R : 0);
        put(b.hit, 'r', 34 + R);
        put(b.hit, 'cx', 0);
      } else {
        const t = o.way ? -o.top : -14, rowW = o.findings.length * 8;
        put(b.hit, 'x', -12); put(b.hit, 'y', t);
        put(b.hit, 'height', (o.way ? 14 : o.low + (is || !o.findings.length ? 2 : 16)) - t);
        put(b.hit, 'width', Math.max(o.lw, o.cw, is ? 0 : rowW) + 32);
      }
    }
    if (b.trunk) {
      const p = bodies.get(b.prev), u = bodies.get(b.up);
      b.trunk.style.display = p || u ? '' : 'none';
      b.trunk.classList.toggle('fork', !!u);
      if (u) {
        // A fork's line leaves its stage to the right, and goes down beside
        // that stage's findings.
        const sx = u.x + (b.stem - u.tx), r = Math.max(0, Math.min(18, b.y - u.y - 10, b.x - 17 - sx));
        put(b.trunk, 'd', `M${f1(u.x + 13)} ${f1(u.y + 11)}Q${f1(sx)} ${f1(u.y + 11)} ${f1(sx)} ${f1(u.y + 44)}V${f1(b.y - r)}q0 ${f1(r)} ${f1(r)} ${f1(r)}H${f1(b.x - 17)}`);
      } else if (p) {
        const m = G.stages.find(s => s.key === b.prev), from = state.open === b.prev && m && m.way.length ? bodies.get(m.way.at(-1).key) : p;
        put(b.trunk, 'd', `M${f1(from.x + (from === p ? 17 : 8))} ${f1(b.y)}H${f1(b.x - 17)}`);
      }
      return;
    }
    const p = bodies.get(b.pb);
    if (!b.link || !p) { if (b.link) put(b.link, 'd', ''); return; }
    const lit = b.kind === 'finding' ? b.l : b.a;
    b.link.style.display = lit < .03 || b.kind === 'finding' && !b.tl && b.l < .05 ? 'none' : '';
    b.link.style.opacity = f1(lit * dim * 100) / 100;
    const side = p.o && p.o.kind === 'step' ? explore.bySide(p.o).length : 0;
    const left = b.x - (b.kind === 'finding' ? 5 : b.kind === 'more' ? 6 : b.kind === 'sw' ? (o.closed ? 12 : o.one ? 0 : 8.5) : 8);
    if (b.kind === 'finding') put(b.link, 'd', o.empty ? '' : `M${f1(p.x)} ${f1(p.y + 7)}C${f1(p.x)} ${f1(b.y)} ${f1(p.x)} ${f1(b.y)} ${f1(left)} ${f1(b.y)}`);
    else if (b.kind === 'sw') put(b.link, 'd', p.o.way ? `M${f1(p.x)} ${f1(p.y + 8)}V${f1(Math.max(p.y + 8, b.y - (o.closed ? 13 : o.one ? 0 : 8.5)))}` : `M${f1(Math.min(p.x + (p.e || 0), left))} ${f1(p.y)}H${f1(left)}`);
    else if (o.way) put(b.link, 'd', `M${f1(p.x + (p.kind === 'stage' ? 17 : 8))} ${f1(b.y)}H${f1(b.x - 8)}`);
    // A fork's button on a step besides the way that nothing else hangs on
    // goes on from the end of its title, as its switch would.
    else if (o.fork && !p.o.way && !bodies.get(b.via)) put(b.link, 'd', `M${f1(Math.min(p.x + (p.e || 0), left))} ${f1(p.y)}H${f1(left)}`);
    else {
      const v = bodies.get(b.via) || p, g = v.x, dy = b.y - v.y, q = dy < 0 ? -1 : 1;
      const c = v.kind === 'stage' ? 17 : v.kind === 'sw' ? v.o.one ? 0 : 8.5 : side === 1 ? 0 : 8.5;
      if (Math.abs(dy) < 1.5) put(b.link, 'd', `M${f1(g + c)} ${f1(v.y)}H${f1(left)}`);
      else {
        const r = Math.max(0, Math.min(16, Math.abs(dy) - c, left - g));
        put(b.link, 'd', `M${f1(g)} ${f1(v.y + q * Math.min(c, Math.abs(dy)))}V${f1(b.y - q * r)}q0 ${f1(q * r)} ${f1(r)} ${f1(q * r)}H${f1(left)}`);
      }
    }
    for (const [i, key] of (b.joins || []).entries()) {
      const a = bodies.get(key), l = (b.jlinks ||= [])[i] ||= el('path', 'side', links);
      const on = a && a.a > .05 && b.a > .05;
      l.style.display = on ? '' : 'none';
      if (!on) continue;
      l.style.opacity = f1(Math.min(a.a, b.a) * 100) / 100;
      const vx = b.x - 22, q = b.y < a.y ? -1 : 1, r = Math.max(0, Math.min(16, Math.abs(b.y - a.y) / 2, vx - a.x - (a.e || 0)));
      put(l, 'd', `M${f1(a.x + (a.e || 0))} ${f1(a.y)}H${f1(vx - r)}q${f1(r)} 0 ${f1(r)} ${f1(q * r)}V${f1(b.y)}`);
    }
  }

  const shapeOnly = () => [...only].every(t => G.typeOf(t).shape !== 'circle');

  let lastFrame = 0, raf = 0;
  function frame(t) {
    const dt = Math.max(0, Math.min(.034, (t - lastFrame) / 1000)), h = dt / 2, e = 1 - Math.exp(-dt * 11);
    lastFrame = t;
    let busy = false;
    const hot = new Set();
    for (const b of bodies.values()) {
      if (t < b.go) { busy = true; continue; }
      if (b.tx === undefined) continue;
      const te = endOf(b);
      const rest = Math.abs(b.tx - b.x) + Math.abs(b.ty - b.y) + Math.abs(b.vx) * .1 + Math.abs(b.vy) * .1 + Math.abs(b.ta - b.a) * 20 + Math.abs(b.tl - b.l) * 20 + Math.abs((b.tr || 0) - b.r) + Math.abs(te - b.e);
      if (rest < .3) {
        if (!b.still) { b.still = true; Object.assign(b, {x: b.tx, y: b.ty, vx: 0, vy: 0, a: b.ta, l: b.tl, r: b.tr || 0, e: te}); hot.add(b); }
        continue;
      }
      b.still = false;
      busy = true;
      hot.add(b);
      for (let i = 0; i < 2; i++) {
        b.vx += ((b.tx - b.x) * 130 - b.vx * 20) * h;
        b.vy += ((b.ty - b.y) * 130 - b.vy * 20) * h;
        b.x += b.vx * h;
        b.y += b.vy * h;
      }
      b.a += (b.ta - b.a) * e;
      b.l += (b.tl - b.l) * e;
      b.r += ((b.tr || 0) - b.r) * e;
      b.e += (te - b.e) * e;
    }
    for (const b of bodies.values()) {
      const p = bodies.get(b.pb), v = bodies.get(b.via), pr = bodies.get(b.prev), up = bodies.get(b.up);
      if (hot.has(b) || hot.has(p) || hot.has(v) || hot.has(pr) || hot.has(up) || (b.joins || []).some(k => hot.has(bodies.get(k))) || pr && wayOf(pr).some(k => hot.has(bodies.get(k)))) paint(b);
    }
    move(t, dt);
    if (!busy && lock && cam.k === lock.k) lock = null;
    raf = busy || lock || cam.to || Math.abs(cam.vx) + Math.abs(cam.vy) > .03 ? requestAnimationFrame(frame) : 0;
  }
  const wayOf = b => b.o && b.o.way && b.o.kind === 'stage' ? b.o.way.map(n => n.key) : [];
  const wake = () => { if (!raf) { lastFrame = performance.now(); raf = requestAnimationFrame(frame); } };
  const paintAll = () => { for (const b of bodies.values()) if (b.tx !== undefined) paint(b); };

  // ---- The camera ----

  const READ = .935;
  const cam = {x: 0, y: 0, k: 1, vx: 0, vy: 0, to: null};
  const clampK = k => Math.max(.1, Math.min(3, k));
  const radius = n => n ? 4 + 8.4 * Math.sqrt(n) : 0;
  function look() {
    world.setAttribute('transform', `translate(${f1(cam.x)} ${f1(cam.y)}) scale(${cam.k.toFixed(4)})`);
    svg.classList.toggle('far', cam.k < .5);
    svg.classList.toggle('farther', cam.k < .3);
  }
  function move(t, dt) {
    if (lock) {
      const q = 1 - Math.exp(-dt * 9);
      cam.k = Math.abs(lock.k - cam.k) > .0005 ? cam.k + (lock.k - cam.k) * q : lock.k;
      cam.x = lock.sx - (lock.b.x + lock.dx) * cam.k;
      cam.y = lock.sy - (lock.b.y + lock.dy) * cam.k;
      look();
    } else if (cam.to) {
      const k = Math.max(0, Math.min(1, (t - cam.t0) / cam.ms)), s = k < .5 ? 4 * k ** 3 : 1 - (2 - 2 * k) ** 3 / 2;
      cam.k = cam.from.k * (cam.to.k / cam.from.k) ** s;
      cam.x = root.clientWidth / 2 - (cam.from.cx + (cam.to.cx - cam.from.cx) * s) * cam.k;
      cam.y = root.clientHeight / 2 - (cam.from.cy + (cam.to.cy - cam.from.cy) * s) * cam.k;
      if (k >= 1) cam.to = null;
      look();
    } else if (Math.abs(cam.vx) + Math.abs(cam.vy) > .03) {
      cam.x += cam.vx * dt * 1000;
      cam.y += cam.vy * dt * 1000;
      const d = Math.exp(-dt * 14);
      cam.vx *= d;
      cam.vy *= d;
      look();
    }
  }
  const beside = () => root.clientWidth > 900 && !card.hidden ? 424 : 0;

  // fly shows the box b, as large as it can be read.
  function fly(b, most = 1.15, whole = false, least = 0) {
    lock = null;
    // What the controls take of the height, above and below.
    const above = Math.max($('draw-types').offsetHeight, $('draw-tools').offsetHeight) + 34, below = $('draw-bottom').offsetHeight + 34;
    const W = root.clientWidth - beside(), H = root.clientHeight - above - below;
    let k = clampK(Math.min(most, (W - Math.min(90, W * .1)) / (b.x1 - b.x0), H / (b.y1 - b.y0)));
    if (W >= 700 && k < least) { k = least; b = {x0: b.x0, x1: Math.min(b.x1, b.x0 + (W - 40) / k), y0: b.y0, y1: Math.min(b.y1, b.y0 + H / k)}; }
    if (W < 700 && whole && k < .6) { k = .6; b = {...b, x0: Math.max(b.x0, b.x1 - (W - 24) / k)}; }
    cam.vx = cam.vy = 0;
    cam.from = {k: cam.k, cx: (root.clientWidth / 2 - cam.x) / cam.k, cy: (root.clientHeight / 2 - cam.y) / cam.k};
    cam.to = {k, cx: (b.x0 + b.x1) / 2 + (root.clientWidth - W) / 2 / k, cy: (b.y0 + b.y1) / 2 + (below - above) / 2 / k};
    cam.t0 = performance.now();
    cam.ms = calm.matches ? 1 : 720;
    wake();
  }
  const join = bs => ({x0: Math.min(...bs.map(b => b.x0)), x1: Math.max(...bs.map(b => b.x1)), y0: Math.min(...bs.map(b => b.y0)), y1: Math.max(...bs.map(b => b.y1))});
  const everything = () => fly(join([...boxes.values()]), 1.15, true);
  const near = n => {
    const b = bodies.get(n.key), a = n.kind === 'step' ? explore.size(width, n) : null;
    return a ? {x0: b.tx - 60, x1: b.tx + Math.max(a.lw, a.cw) + 40, y0: b.ty - (a.top || 0) - 20, y1: b.ty + 40 + (state.shown.includes(n.key) ? 26 * explore.marksOf(n).length : 0)} : {x0: b.tx - 60, x1: b.tx + 200, y0: b.ty - 40, y1: b.ty + 40};
  };
  // keepIn moves the view so that what the keyboard reached is in it.
  function keepIn(b) {
    const x = b.tx * cam.k + cam.x, y = b.ty * cam.k + cam.y;
    if (x > 40 && x < root.clientWidth - 60 - beside() && y > 90 && y < root.clientHeight - 90) return;
    lock = null;
    cam.to = null;
    cam.x = root.clientWidth / 2 - beside() / 2 - b.tx * cam.k;
    cam.y = root.clientHeight / 2 - b.ty * cam.k;
    look();
  }
  // What was clicked stays under the pointer, whatever moves, so that a
  // second click takes the first one back.
  function hold(b) {
    const p = pressed && pressed.b === b ? pressed : null;
    const x = p ? p.x : b.x * cam.k + cam.x, y = p ? p.y : b.y * cam.k + cam.y;
    cam.to = null;
    cam.vx = cam.vy = 0;
    return lock = {b, sx: x, sy: y, dx: (x - cam.x) / cam.k - b.x, dy: (y - cam.y) / cam.k - b.y, k: cam.k};
  }
  // room zooms out, if that is what it takes to see what is new, around what
  // was clicked; never so far that titles can't be read.
  function room(l, m) {
    const W = root.clientWidth - beside() - 30, H = root.clientHeight - 70, px = l.b.tx + l.dx, py = l.b.ty + l.dy, b = boxes.get(m.key);
    let k = cam.k;
    if (!b) return;
    if (b.x1 > px) k = Math.min(k, (W - l.sx) / (b.x1 - px));
    if (b.y1 > py) k = Math.min(k, (H - l.sy) / (b.y1 - py));
    l.k = Math.min(cam.k, Math.max(k, READ));
  }
  function zoom(k, x = root.clientWidth / 2, y = root.clientHeight / 2) {
    cam.to = lock = undo = null;
    k = clampK(k);
    cam.x = x - (x - cam.x) * k / cam.k;
    cam.y = y - (y - cam.y) * k / cam.k;
    cam.k = k;
    look();
  }

  // pan moves the view by a part of it, to where x and y point.
  function pan(x, y) {
    cam.to = lock = null;
    cam.x += x * root.clientWidth * .3;
    cam.y += y * root.clientHeight * .3;
    look();
  }

  // ---- Doing things ----

  // undo is the scale before the last click, so that the same click goes back
  // to it.
  let undo = null;
  const stageOf = o => o.stage || o.of && o.of.stage || null;

  // tapped is a click on b, or on the i at its title if info is true. Browsers
  // move a touch to what is near it, so what the finger was put on counts.
  function tapped(e, b, info) {
    if (e.pointerType === 'touch' && pressed) { b = pressed.b; info = pressed.info; }
    if (info) details(b.o);
    else act(b.o);
  }

  // A fork's button opens the fork in its place, under the pointer, and a
  // click there brings the button back to where it was. forkBack is what
  // that click goes back to.
  let forkBack = null;
  function swap(from, next, to, dx = 0, dy = 0) {
    const l = hold(bodies.get(from));
    closeCard();
    tip.hidden = true;
    state = next;
    $('draw-how').hidden = state.open === '';
    settle();
    lock = {b: bodies.get(to), sx: l.sx, sy: l.sy, dx, dy, k: cam.k};
    wake();
    return l;
  }

  // act does what a click on a thing does. Whatever it does, the same click
  // takes back.
  function act(o) {
    if (o.fork) {
      const back = {key: o.fork.key, pill: o.key, state};
      const l = swap(o.key, explore.press(state, o), o.fork.key);
      forkBack = {...back, dx: l.dx, dy: l.dy};
      return;
    }
    if (o.kind === 'stage' && forkBack && forkBack.key === o.key && state.open === o.key) {
      const back = forkBack;
      forkBack = null;
      return swap(o.key, back.state, back.pill, back.dx, back.dy);
    }
    forkBack = null;
    tip.hidden = true;
    if (o.kind === 'finding') {
      if (o.empty) return;
      if (!card.hidden && card.of === o.key) closeCard();
      else details(o);
      return;
    }
    closeCard();
    state = explore.press(state, o);
    if (o.kind === 'stage') {
      $('draw-how').hidden = state.open === '';
      settle();
      if (state.open === '') everything();
      else fly(boxes.get(o.key), 1.1, false, READ);
      return;
    }
    const still = lock && lock.b.key === o.key;
    const b = bodies.get(o.key), l = hold(b), m = stageOf(o);
    const back = undo && undo.key === o.key && (still || undo.flying || Math.abs(cam.k - undo.to) < .002) ? undo.k : 0;
    settle();
    if (back) l.k = back;
    else if (m) room(l, m);
    undo = back ? null : {key: o.key, k: cam.k, to: l.k};
    wake();
  }

  function closeCard() { card.hidden = true; card.of = ''; }

  function collapse() {
    forkBack = null;
    state = explore.start();
    closeCard();
    $('draw-how').hidden = true;
    settle();
    everything();
  }

  function reveal(n, shown) {
    forkBack = null;
    state = explore.reveal(state, n, shown);
    $('draw-how').hidden = false;
    settle();
    fly(join([near(n)]), 1.1);
  }

  // show the step or the finding that was asked for by its step's id.
  function goTo(id) {
    const n = G.steps.get(id);
    if (n) { details(n); reveal(n, false); }
    return !!n;
  }

  // details are beside the map: a step's sentence, posts, and, on the page's
  // own map, its forms, from the lists.
  function listItem(n) {
    const li = at === opened ? document.getElementById(String(n.id)) : null;
    return li && lists.contains(li) ? li : null;
  }

  function details(o) {
    const n = o.kind === 'step' ? o : o.at;
    tip.hidden = true;
    card.replaceChildren();
    const x = ht('button', 'draw-x', '×');
    x.type = 'button';
    x.setAttribute('aria-label', 'Close the details');
    x.onclick = closeCard;
    card.append(x);
    card.className = o.kind === 'finding' ? 'k-' + hue(o.type) : '';
    if (o.kind === 'finding') {
      card.append(ht('p', 'draw-k', G.typeOf(o.type).name + (n ? ', in ' : '')));
      if (n) card.append(link('#' + n.id, 'draw-of', n.title));
      card.append(ht('h3', '', o.name));
      if (o.text.length) card.append(ht('p', 'draw-text', ...sentence(o.text)));
      card.append(postLine(o.post));
      const li = n && listItem(n) && listItem(n).querySelector(`[data-post="${o.post}"]`);
      if (li) card.append(ht('div', 'draw-forms', ...[...li.querySelectorAll(':scope > .marks, :scope > .marking')].map(e => e.cloneNode(true))));
      card.of = o.key;
    } else {
      card.append(ht('h3', '', o.title));
      if (o.pending) card.append(ht('p', 'draw-text dim', 'What came of it isn’t known yet.'));
      else if (o.text.length) card.append(ht('p', 'draw-text', ...sentence(o.text)));
      for (const c of o.cap) card.append(ht('p', 'draw-cap', c));
      for (const t of o.types) card.append(ht('p', 'draw-cap', G.typeOf(t).name));
      const li = listItem(o);
      if (li) {
        const more = li.querySelector(':scope > .mstep-more').cloneNode(true);
        more.open = true;
        more.classList.add('draw-more');
        card.append(...findingsOf(o), more);
      } else card.append(...plain(o));
      card.of = o.key;
    }
    card.hidden = true;
    void card.offsetWidth;
    card.hidden = false;
  }
  const findingsOf = n => n.findings.length ? [ht('ul', 'map-list', ...n.findings.map(f => ht('li', 'finding k-' + hue(f.type), ht('b', '', f.name), ' ', ...sentence(f.text))))] : [];

  const postLine = id => {
    const p = thread.get(id);
    return ht('div', 'draw-post', link(threadURL(id), '', p ? `#${id} ${p.heading}` : `#${id}`), ht('small', '', p ? `${p.who}, ${p.when}` : ''));
  };

  // plain are the details of a step of a map that the page's lists don't
  // have: one at another post.
  function plain(n) {
    const out = [];
    const list = (title, kids) => { if (kids.length) out.push(ht('h4', '', title), ht('ul', 'map-list', ...kids)); };
    const step = s => link('#' + s.id, '', s.title);
    list('Goes on from', n.origins.map(([id, post]) => ht('li', '', G.steps.get(id) ? step(G.steps.get(id)) : `#${id}`, ' at ', link(threadURL(post), '', '#' + post))));
    list('Leads to', n.leads.map(([s, post]) => ht('li', '', step(s), ' from ', link(threadURL(post), '', '#' + post))));
    list('Relations', [...n.relations.map(r => ht('li', '', link(threadURL(r.post), '', '#' + r.post), ` ${r.key} `, link(threadURL(r.to), '', '#' + r.to))), ...n.back.map(([s, r]) => ht('li', '', step(s), ` ${r.key} `, link(threadURL(r.to), '', '#' + r.to)))]);
    list('Posts', n.posts.map(id => ht('li', '', postLine(id))));
    out.push(...findingsOf(n));
    out.push(ht('p', 'draw-cap', 'Marks and forms are in the lists: ', link(listsURL(), '', 'this map in lists')));
    return out;
  }
  const listsURL = () => `/b/${data.board}/explore?view=lists${at === last ? '' : '&at=' + G.at}`;

  // point lights up a step's way back to the main line, and, dashed, its
  // other origins and relations.
  function point(o) {
    for (const p of links.querySelectorAll('.on')) p.classList.remove('on');
    ties.replaceChildren();
    if (!o || !o.key) return;
    for (let b = bodies.get(o.key), i = 0; b && i < 80; b = bodies.get(b.pb), i++) {
      if (b.link && !(b.kind === 'finding' && !b.tl)) b.link.classList.add('on');
      if (b.kind === 'step' && !b.o.way && b.via && bodies.get(b.via)) bodies.get(b.via).link.classList.add('on');
    }
    if (o.kind !== 'step') return;
    const seen = new Set();
    const others = [...o.origins.map(([id]) => G.steps.get(id)), ...o.leads.map(l => l[0]), ...o.relations.map(r => G.steps.get(r.step)), ...o.back.map(r => r[0])];
    for (const n of others) {
      const b = n && bodies.get(n.key), m = bodies.get(o.key);
      if (!b || !m || !b.ta || b.off || b === m || seen.has(b) || n === o.up) continue;
      seen.add(b);
      const dx = Math.max(40, Math.abs(m.tx - b.tx) * .4);
      el('path', '', ties, {d: `M${f1(b.tx)} ${f1(b.ty)}C${f1(b.tx + dx)} ${f1(b.ty - 30)} ${f1(m.tx - dx)} ${f1(m.ty - 30)} ${f1(m.tx)} ${f1(m.ty)}`});
    }
  }

  function hint(o, e) {
    if (e.pointerType === 'touch' || drag || o.empty) return;
    const tally = fs => data.types.map(t => [t.name, fs.filter(f => f.type === t.id).length]).filter(z => z[1]).map(z => z.join(' ')).join('   ');
    let head = o.title || o.name, body = [], foot = '';
    if (o.kind === 'finding') { body = o.text; foot = `${G.typeOf(o.type).name}   #${o.post}` + (o.again && o.again.at ? `   in ${o.again.at.title}` : ''); }
    else if (o.kind === 'sw') { head = `${o.closed ? 'Unfold' : 'Fold'} the ${o.count} ${o.count === 1 ? 'step' : 'steps'} after it`; body = o.closed ? [{t: explore.bySide(o.of).map(k => k.title).slice(0, 5).join(', ')}] : []; foot = tally(o.leaves); }
    else if (o.fork) { head = o.fork.name; body = o.fork.sentence ? [{t: o.fork.sentence}] : []; foot = 'A stage that goes on from here' + (o.fork.alive ? ', also being done' : ''); }
    else if (o.kind === 'more') { body = [{t: o.rest.map(h => h.title).slice(0, 6).join(', ')}]; foot = tally(o.leaves); }
    else { body = o.kind === 'stage' ? (o.sentence ? [{t: o.sentence}] : []) : o.pending ? [{t: 'What came of it isn’t known yet.'}] : o.text; foot = tally(o.kind === 'stage' ? o.leaves : o.findings); }
    tip.replaceChildren(ht('b', '', head), ht('span', '', body.map(p => p.t).join('')), ht('small', '', foot));
    tip.hidden = false;
    const r = tip.getBoundingClientRect();
    tip.style.left = Math.max(8, Math.min(innerWidth - r.width - 12, e.clientX + 18)) + 'px';
    tip.style.top = (e.clientY + 20 + r.height > innerHeight ? e.clientY - r.height - 16 : e.clientY + 20) + 'px';
  }

  // ---- Types, finding, and looking back ----

  function buildTypes() {
    for (const t of data.types) {
      const b = ht('button', `draw-type k-${t.color}`, ht('i', `draw-dot ${t.shape}`), t.name);
      b.type = 'button';
      b.setAttribute('aria-pressed', only.has(t.id));
      b.onclick = () => {
        only.has(t.id) ? only.delete(t.id) : only.add(t.id);
        b.setAttribute('aria-pressed', only.has(t.id));
        paintAll();
      };
      $('draw-types').append(b);
    }
  }

  let hits = [], hit = 0;
  function seek() {
    const words = $('draw-q').value.trim();
    for (const b of bodies.values()) b.g.classList.remove('found');
    hits = words ? explore.find(G, words) : [];
    hit = 0;
    $('draw-hits').textContent = words ? hits.length ? `${hits.length}, Enter goes to each` : 'None' : '';
    for (const o of hits) { const b = bodies.get(o.key); if (b) b.g.classList.add('found'); }
  }
  function jump() {
    if (!hits.length) return;
    const o = hits[hit++ % hits.length], n = o.kind === 'step' ? o : o.at;
    // One of a post that is in no step isn't on the map, but has details.
    if (n) reveal(n, o.kind === 'finding');
    details(o);
    $('draw-hits').textContent = `${(hit - 1) % hits.length + 1} of ${hits.length}`;
  }

  // see shows map i, of the times.
  function see(i) {
    at = Math.max(0, Math.min(last, i));
    G = explore.model(data, at);
    forkBack = null;
    if (state.open && !G.stages.some(m => m.key === state.open)) state = explore.start();
    settle();
    const p = data.posts[at];
    $('draw-when').textContent = at === last ? 'Now' : p ? `#${p.id}, ${p.when.split(', ').slice(1, 2).join('') || p.when}` : '';
    $('draw-when').title = p ? p.when : '';
    $('draw-time').value = at;
    seek();
    paintAll();
  }
  let playing = 0;
  const stopPlaying = () => { cancelAnimationFrame(playing); playing = 0; $('draw-play').textContent = '▶'; };
  function play() {
    if (playing) return stopPlaying();
    $('draw-play').textContent = '❚❚';
    const from = at >= last ? 0 : at, t0 = performance.now(), ms = Math.max(2000, Math.min(12000, last * 60)) * (1 - from / last);
    let shown = -1;
    const step = t => {
      const i = from + Math.floor((t - t0) / ms * (last - from));
      if (i >= last) { see(last); stopPlaying(); return everything(); }
      if (i !== shown) { shown = i; see(i); if (G.stages.length) everything(); }
      playing = requestAnimationFrame(step);
    };
    playing = requestAnimationFrame(step);
  }

  // ---- The other parts of the page ----

  const boxFindings = (title, role) => {
    const fs = G.findings.filter(f => G.typeOf(f.type).role === role);
    const list = fs.map(f => { const li = ht('li', 'finding k-' + hue(f.type), ht('b', '', f.name), ' ', ...sentence(f.text)); if (f.at) li.append(' ', link('#' + f.at.id, 'draw-of', 'in ' + f.at.title)); li.append(' ', link(threadURL(f.post), 'dim', '#' + f.post)); return li; });
    const b = ht('ul', 'map-list', ...list);
    return [ht('h3', '', title), list.length ? b : ht('p', 'dim', 'Nothing.')];
  };
  function panel(title, kids) {
    tip.hidden = true;
    card.className = '';
    const x = ht('button', 'draw-x', '×');
    x.type = 'button';
    x.setAttribute('aria-label', 'Close');
    x.onclick = closeCard;
    card.replaceChildren(x, ...kids);
    card.of = 'panel ' + title;
    card.hidden = false;
  }
  const more = () => {
    const kids = [ht('h3', '', 'More')];
    for (const s of lists.querySelectorAll('[data-panel]')) { const c = s.cloneNode(true); c.open = true; kids.push(c); }
    if (kids.length === 1) kids.push(ht('p', 'dim', 'Nothing is left out or waiting to be placed.'));
    if (at !== opened) kids.push(ht('p', 'draw-cap', 'As of the page that was loaded: ', link(listsURL(), '', 'this map in lists')));
    panel('More', kids);
  };

  // ---- Starting ----

  function zoomButtons() {
    $('draw-in').onclick = () => zoom(cam.k * 1.3);
    $('draw-out').onclick = () => zoom(cam.k / 1.3);
    for (const [id, x, y] of [['draw-left', 1, 0], ['draw-right', -1, 0], ['draw-up', 0, 1], ['draw-down', 0, -1]]) $(id).onclick = () => pan(x, y);
    $('draw-fit').onclick = everything;
    $('draw-all').onclick = collapse;
    $('draw-first').onclick = () => panel('Before', boxFindings('Read before you start', 'warn'));
    $('draw-waits').onclick = () => panel('Waiting', boxFindings('Waiting', 'wait'));
    $('draw-more').onclick = more;
    $('draw-play').onclick = play;
    $('draw-time').addEventListener('input', () => { stopPlaying(); see(+$('draw-time').value); });
    $('draw-q').addEventListener('input', seek);
    $('draw-q').addEventListener('keydown', e => { if (e.key === 'Enter') jump(); });
    card.addEventListener('click', e => { const a = e.target.closest('a[href^="#"]'); if (a && goTo(+a.getAttribute('href').slice(1))) e.preventDefault(); });
  }

  function pointers() {
    const pos = e => { const r = svg.getBoundingClientRect(); return [e.clientX - r.left, e.clientY - r.top]; };
    const pts = new Map();
    svg.addEventListener('wheel', e => {
      e.preventDefault();
      const [x, y] = pos(e);
      if (e.ctrlKey || Math.abs(e.deltaX) < 1) zoom(cam.k * Math.exp(-e.deltaY * (e.ctrlKey ? .008 : .0015)), x, y);
      else { cam.to = null; cam.x -= e.deltaX; cam.y -= e.deltaY; look(); }
      tip.hidden = true;
    }, {passive: false});
    svg.addEventListener('pointerdown', e => {
      pts.set(e.pointerId, pos(e));
      moved = false;
      cam.to = null;
      cam.vx = cam.vy = 0;
      drag = {t: e.timeStamp};
      // A click before the view has come to rest still takes the one before back.
      if (undo && lock && lock.b.key === undo.key) undo.flying = true;
      lock = null;
      pressed = null;
      // Browsers move a touch's target to what is near it: what is at the place counts.
      const on = document.elementFromPoint(e.clientX, e.clientY) || e.target, g = on.closest('.nd');
      if (g) for (const b of bodies.values()) if (b.g === g) { const [x, y] = pos(e); pressed = {b, x, y, info: !!on.closest('.info')}; }
    });
    addEventListener('pointermove', e => {
      if (!pts.has(e.pointerId)) return;
      const [x, y] = pos(e), [px, py] = pts.get(e.pointerId);
      if (pts.size === 2) {
        const o = [...pts].find(([i]) => i !== e.pointerId)[1];
        zoom(cam.k * Math.hypot(x - o[0], y - o[1]) / Math.max(1, Math.hypot(px - o[0], py - o[1])), (x + o[0]) / 2, (y + o[1]) / 2);
        moved = true;
      } else {
        if (!moved && Math.hypot(x - px, y - py) < 4) return;
        moved = true;
        svg.classList.add('drag');
        tip.hidden = true;
        const dt = Math.max(1, e.timeStamp - drag.t), cap = v => Math.max(-2.2, Math.min(2.2, v));
        cam.vx = cap(.5 * (x - px) / dt + .5 * cam.vx);
        cam.vy = cap(.5 * (y - py) / dt + .5 * cam.vy);
        drag.t = e.timeStamp;
        cam.x += x - px;
        cam.y += y - py;
        look();
      }
      pts.set(e.pointerId, [x, y]);
    });
    const lift = e => {
      if (!pts.delete(e.pointerId)) return;
      svg.classList.remove('drag');
      if (!pts.size) {
        if (!moved || e.timeStamp - drag.t > 50) cam.vx = cam.vy = 0;
        drag = null;
        wake();
        setTimeout(() => { moved = false; });
      }
    };
    addEventListener('pointerup', lift);
    addEventListener('pointercancel', lift);
    addEventListener('resize', () => { if (!root.hidden) everything(); });
    addEventListener('keydown', e => {
      if (root.hidden || e.key !== 'Escape') return;
      if (!card.hidden) closeCard();
      else collapse();
    });
    addEventListener('hashchange', () => { const id = +location.hash.slice(1); if (!root.hidden && id) goTo(id); });
  }

  function begin() {
    if (started) return;
    started = true;
    buildTypes();
    zoomButtons();
    pointers();
    $('draw-time').max = last;
    G = explore.model(data, at);
    $('draw-q').value = asked.q;
    arrange();
    ready = true;
    for (const b of bodies.values()) {
      if (b.kind === 'stage') Object.assign(b, {x: b.tx, y: b.ty, a: b.ta, l: b.tl});
      else if (b.kind === 'finding') { const i = G.stages.indexOf(b.o.at && b.o.at.stage); b.go = calm.matches ? 0 : performance.now() + 120 + Math.max(0, i) * 150 + Math.random() * 240; }
    }
    $('draw-time').value = at;
    everything();
    const to = cam.to;
    cam.to = null;
    cam.k = to.k;
    cam.x = root.clientWidth / 2 - to.cx * to.k;
    cam.y = root.clientHeight / 2 - to.cy * to.k;
    look();
    see(at);
    const id = +location.hash.slice(1);
    if (id) goTo(id);
    else if (asked.q) seek();
  }

  function show(wide) {
    root.hidden = !wide;
    lists.hidden = wide;
    document.documentElement.classList.toggle('drawing', wide);
    if (!wide) return;
    if (started) everything();
    else begin();
  }
  roomy.addEventListener('change', () => show(roomy.matches));
  show(roomy.matches);

  // What the hand checks read: nothing in the page uses it.
  window.exploreMap = {get G() { return G; }, get state() { return state; }, get boxes() { return boxes; }, bodies, cam, act, see, reveal, details, goTo, collapse, everything, jump, width, explore, data, card};
})();

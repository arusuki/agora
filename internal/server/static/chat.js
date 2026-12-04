// A room's page, live. The server holds the request for the messages after
// the last one shown until the room has some, or for about half a minute,
// and answers with their HTML, which this file appends before it asks again.
// It asks only that one address, and writes nothing: the form that says a
// message is a plain one, and the page works without this file.
'use strict';

(() => {
  const log = document.getElementById('log');
  const live = document.getElementById('live');
  const feed = log ? log.dataset.feed : '';
  // The address is the server's own: /r/ROOM/messages.
  if (!/^\/r\/[a-z][a-z0-9-]{0,31}\/messages$/.test(feed)) return;

  // What the server holds a request for, with a little more.
  const PATIENCE = 60000;
  // Where it answers empty sooner than this, it is asked again after a pause.
  const QUICK = 1000;

  let last = Number(log.dataset.after) || 0;
  let failures = 0;

  const status = text => { if (live) live.textContent = text; };

  // append adds the messages that html has, those after the last one shown,
  // and scrolls to them if the page was at its end.
  function append(html) {
    const found = new DOMParser().parseFromString(html, 'text/html');
    const added = Array.from(found.body.children).filter(li => Number(li.dataset.id) > last);
    if (added.length === 0) return false;
    const root = document.documentElement;
    const atEnd = window.innerHeight + window.scrollY >= root.scrollHeight - 160;
    log.append(...added);
    last = Number(added[added.length - 1].dataset.id);
    if (atEnd) added[added.length - 1].scrollIntoView({block: 'end'});
    return true;
  }

  async function poll() {
    const asked = Date.now();
    let pause = 0;
    try {
      const signal = typeof AbortSignal.timeout === 'function' ? AbortSignal.timeout(PATIENCE) : undefined;
      const response = await fetch(feed + '?after=' + last, {signal});
      if (!response.ok) throw new Error('status ' + response.status);
      const html = await response.text();
      const empty = html.trim() === '';
      // Something that isn't new messages is a failure, too.
      if (!append(html) && !empty) throw new Error('no messages');
      failures = 0;
      status('');
      if (empty && Date.now() - asked < QUICK) pause = QUICK;
    } catch (e) {
      failures++;
      status('Reconnecting…');
      pause = Math.min(60000, 1000 * 2 ** (failures - 1));
    }
    setTimeout(poll, pause);
  }

  poll();
})();

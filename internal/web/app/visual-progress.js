// The strip belongs to the turn, not the current tab. Only accept the
// server's small JPEG previews. Never fetch a URL supplied by tool output.
(() => {
  const sources = new Set(['page', 'window', 'android', 'browser', 'art']);
  const strips = new WeakMap();
  const element = (tag, cls, text) => {
    const node = document.createElement(tag);
    node.className = cls;
    if (text) node.textContent = text;
    return node;
  };
  const button = (text, action) => {
    const el = element('button', '', text);
    el.type = 'button';
    el.onclick = action;
    return el;
  };
  const image = frame => {
    const img = element('img', '');
    img.alt = frame.label;
    img.src = frame.src;
    return img;
  };

  // Fit each image independently. A click inside either view magnifies
  // the same relative point in both, ignoring the surrounding letterbox.
  function toggleDetails(stage, selected, ev) {
    const buttons = [...stage.querySelectorAll('.visual-detail')];
    const zooming = selected.getAttribute('aria-pressed') !== 'true';
    const img = selected.firstElementChild, box = selected.getBoundingClientRect();
    if (zooming && !buttons.every(b => b.firstElementChild.naturalWidth)) return;
    const fit = Math.min(box.width / img.naturalWidth, box.height / img.naturalHeight);
    const focus = (pos, start, span, pixels) => ev.detail ?
      Math.max(0, Math.min(1, .5 + (pos - start - span / 2) / (pixels * fit))) : .5;
    const x = focus(ev.clientX, box.left, box.width, img.naturalWidth);
    const y = focus(ev.clientY, box.top, box.height, img.naturalHeight);
    for (const b of buttons) {
      const area = b.parentElement, {naturalWidth:w,naturalHeight:h} = b.firstElementChild;
      b.setAttribute('aria-pressed',String(zooming));
      if (!zooming) {
        b.style.width = b.style.height = '';
        area.scrollTo(0,0);
        continue;
      }
      const scale = 2.5 * Math.min(area.clientWidth / w, area.clientHeight / h);
      b.style.width = Math.ceil(w * scale) + 'px';
      b.style.height = Math.ceil(h * scale) + 'px';
      area.scrollTo((x - .5) * w * scale + (b.offsetWidth - area.clientWidth) / 2,
                    (y - .5) * h * scale + (b.offsetHeight - area.clientHeight) / 2);
    }
  }

  function describeSize(frame, img) {
    frame.format = img.naturalHeight > img.naturalWidth ? 'tall' : 'wide';
    if (frame.kind === 'page' || frame.kind === 'browser') frame.label = gregalT('visual.' + frame.format);
    img.alt = frame.label;
  }


  // Build once, append new images in order. Streaming updates must not
  // replace a focused tile, reveal a different frame or change scroll.
  function makeOverview(frames, pick, pin) {
    const board = element('div', 'visual-overview');
    board.hidden = true;
    board.setAttribute('role','group');
    board.setAttribute('aria-label', gregalT('visual.overview'));
    const tiles = [];
    function insert(frame, i) {
      const tile = element('div','visual-choice');
      const open = button('', () => pick(i));
      open.className = 'visual-pick';
      const fixed = button('', () => pin(i));
      fixed.className = 'visual-pin';
      const img = image(frame);
      const caption = element('bdi', '');
      const ordinal = element('b', '', String(i + 1).padStart(2, '0'));
      const label = () => {
        caption.textContent = frame.asset || frame.label;
        open.title = (i + 1) + ' · ' + frame.label;
        open.setAttribute('aria-label', gregalT('visual.open') + ' ' + open.title);
        fixed.title = gregalT('visual.pin');
        fixed.setAttribute('aria-label', fixed.title + ' · ' + open.title);
      };
      img.onload = () => { describeSize(frame, img); label(); };
      label();
      open.append(img, ordinal, caption);
      tile.append(open, fixed);
      board.append(tile);
      tiles.push({open, fixed});
    }
    function sync(index, anchor) {
      if (board.hidden) return;
      for (let i = tiles.length; i < frames.length; ++i) insert(frames[i], i);
      tiles.forEach(({open, fixed}, i) => {
        open.setAttribute('aria-current', String(i === index));
        fixed.setAttribute('aria-pressed', String(i === anchor));
      });
    }
    function focus(i) {
      const target = tiles[i]?.open;
      if (!target) return;
      target.focus({preventScroll:true});
      target.scrollIntoView({block:'nearest'});
    }
    function move(index, delta) {
      const i = tiles.findIndex(t => t.open === document.activeElement || t.fixed === document.activeElement);
      focus(i === -1 ? index : i + delta);
    }
    return {board, sync, focus, move};
  }

  function show(group, row, frames, index) {
    const dlg = element('dialog', 'visual-viewer');
    dlg.setAttribute('aria-label', gregalT('visual.title'));
    const controls = element('div', 'visual-controls');
    const stage = element('div', 'visual-stage');
    const pos = button('', () => toggleOverview(grid.board.hidden));
    pos.className = 'visual-position';
    pos.title = gregalT('visual.overview');
    pos.setAttribute('aria-live', 'polite');
    let anchor = -1, following = false;
    const grid = makeOverview(frames, i => {
      if (i === anchor) anchor = -1;
      index = i;
      toggleOverview(false, true);
    }, i => {
      anchor = i === anchor ? -1 : i;
      if (anchor === index) index = index + 1 < frames.length ? index + 1 : index - 1;
      render();
    });
    function toggleOverview(open, redraw = false) {
      stopFollowing();
      grid.board.hidden = !open;
      stage.hidden = open;
      if (redraw) render();
      else updateControls();
      if (open) grid.focus(index);
      else pos.focus({preventScroll:true});
    }
    const running = () => group.classList?.contains('running');
    const follow = button(gregalT('visual.live'), () => {
      if (!running()) return;
      following = !following;
      if (following) {
        grid.board.hidden = true;
        stage.hidden = false;
        if (frames.length - 1 !== anchor) index = frames.length - 1;
        render();
      } else updateControls();
    });
    follow.className = 'visual-follow';
    follow.title = gregalT('visual.follow');
    follow.setAttribute('aria-label', follow.title);
    const stopFollowing = () => {
      following = false;
      follow.setAttribute('aria-pressed', 'false');
    };
    const move = delta => {
      if (!grid.board.hidden) return grid.move(index, delta);
      let next = index + delta;
      if (next === anchor) next += delta;
      if (next >= 0 && next < frames.length) { stopFollowing(); index = next; render(); }
    };
    const previous = button('←', () => move(-1));
    previous.setAttribute('aria-label', gregalT('visual.previous'));
    const next = button('→', () => move(1));
    next.setAttribute('aria-label', gregalT('visual.next'));
    const compare = button(gregalT('visual.compare'), () => {
      stopFollowing();
      if (anchor !== -1) anchor = -1;
      else {
        // A web view may come from the page tool or an interactive browser.
        const surface = f => f.kind === 'browser' ? 'page' : f.kind;
        const earlier = (f, i) => i < index && surface(f) === surface(frames[index]);
        anchor = frames.findLastIndex((f, i) => earlier(f, i) && f.format === frames[index].format);
        if (anchor === -1) anchor = frames.findLastIndex(earlier);
        if (anchor === -1) anchor = index > 0 ? index - 1 : 0;
        if (index === anchor) index++;
      }
      render();
    });
    compare.className = 'visual-compare';
    compare.title = gregalT('visual.compare');
    compare.setAttribute('aria-label', compare.title);
    const close = button(gregalT('ui.close'), () => dlg.close());
    close.autofocus = true;
    close.className = 'visual-close';
    close.setAttribute('aria-label', gregalT('ui.close'));
    const pending = button(gregalT('visual.pending'), () => {
      const current = decision();
      if (!current) return;
      // Leave the actual choice and its permissions to the existing card.
      dlg.close();
      const section = current.closest('details.work-group');
      if (section) section.open = true;
      current.scrollIntoView({block:'center'});
    });
    pending.className = 'visual-pending';
    pending.hidden = true;
    const decision = () => row.parentNode?.querySelector?.('.work-group.running .approve:not(.resolved) .row button, .work-group.running .qcard .qfree input')?.closest('.approve,.qcard');
    let waiting = null;
    const showDecision = () => {
      const current = decision();
      if (current === waiting) return;
      waiting = current;
      if (waiting) {
        watch.observe(waiting, {childList:true, subtree:true});
        announce.textContent = gregalT('visual.pending');
      } else {
        announce.textContent = '';
        if (document.activeElement === pending) close.focus({preventScroll:true});
      }
      pending.hidden = !waiting;
    };
    const announce = element('span', 'visual-alert');
    announce.setAttribute('role','status');
    const updateControls = () => {
      if (frames.length > 1 && !previous.parentNode) controls.prepend(previous, pos, next, compare);
      pos.textContent = (index + 1) + ' / ' + frames.length;
      const overview = !grid.board.hidden;
      pos.setAttribute('aria-expanded', String(overview));
      pos.setAttribute('aria-label', pos.title + ' · ' + pos.textContent);
      grid.sync(index, anchor);
      previous.disabled = overview || index === 0 || (index === 1 && anchor === 0);
      next.disabled = overview || index === frames.length - 1 || (index === frames.length - 2 && anchor === frames.length - 1);
      compare.disabled = overview;
      compare.setAttribute('aria-pressed', String(anchor !== -1));
      if (!running()) {
        stopFollowing();
        if (document.activeElement === follow) close.focus({preventScroll:true});
        follow.hidden = true;
      } else {
        follow.hidden = false;
        follow.setAttribute('aria-pressed', String(following));
      }
    };
    const render = () => {
      // Keep ArrowLeft/ArrowRight and Escape inside the modal when the
      // keyboard focus was on a zoom button replaced by this navigation.
      const currentPane = [...stage.querySelectorAll('.visual-detail')].indexOf(document.activeElement);
      updateControls();
      stage.replaceChildren();
      for (const i of anchor === -1 ? [index] : [anchor, index]) {
        const fig = element('figure', frames[i].format || '');
        const area = element('div', 'visual-canvas');
        const detail = button('', ev => {
          stopFollowing();
          toggleDetails(stage, detail, ev);
        });
        detail.className = 'visual-detail';
        detail.setAttribute('aria-label', gregalT('visual.zoom') + ' · ' + frames[i].label);
        detail.setAttribute('aria-pressed','false');
        const view = image(frames[i]);
        const label = element('figcaption', '', (i + 1) + ' · ' + frames[i].label);
        // In live mode the modal can paint before the matching thumbnail.
        view.onload = () => {
          describeSize(frames[i], view);
          fig.className = frames[i].format;
          label.textContent = (i + 1) + ' · ' + frames[i].label;
          label.title = label.textContent;
          detail.setAttribute('aria-label', gregalT('visual.zoom') + ' · ' + frames[i].label);
        };
        detail.append(view);
        area.append(detail);
        fig.append(area, label);
        stage.append(fig);
      }
      if (currentPane >= 0) stage.querySelectorAll('.visual-detail')[currentPane]?.focus({preventScroll:true});
    };
    if (running()) controls.append(follow);
    controls.append(close);
    dlg.append(controls, stage, pending, announce, grid.board);
    dlg.addEventListener('cancel', ev => {
      if (grid.board.hidden) return;
      ev.preventDefault();
      toggleOverview(false);
    });
    dlg.addEventListener('keydown', ev => {
      if (ev.key === 'ArrowLeft' || ev.key === 'ArrowRight') {
        ev.preventDefault();
        move(ev.key === 'ArrowLeft' ? -1 : 1);
      }
    });
    // Do not leave an old session's preview open after switching projects.
    const watch = new MutationObserver(records => {
      if (!row.isConnected) { dlg.close(); return; }
      // A final checkpoint and the work-group close can share a microtask.
      if (following && records.some(r => r.target === row)) {
        index = frames.length - 1;
        render();
      } else if (records.some(r => r.target === row || r.target === group)) updateControls();
      showDecision();
    });
    // A selection stays put until the user explicitly follows live frames.
    watch.observe(group, {attributes:true, attributeFilter:['class']});
    watch.observe(row, {childList:true});
    watch.observe(row.parentNode, {childList:true});
    showDecision();
    dlg.addEventListener('close', () => { watch.disconnect(); dlg.remove(); }, {once:true});
    dlg.addEventListener('click', ev => { if (ev.target === dlg) dlg.close(); });
    render();
    document.body.append(dlg);
    dlg.showModal();
  }

  window.gregalVisual = (group, data) => {
    const asset = data?.name === 'local_art' && data.visual_kind === 'art' &&
      typeof data.visual_asset === 'string' && /^[\p{L}\p{N}][\p{L}\p{N}_.·’' -]{0,75}\.png$/iu.test(data.visual_asset)
      ? data.visual_asset : '';
    addFrame(group, data?.visual_kind, data?.visual, asset);
    if (['page','browser','android'].includes(data?.visual_kind)) addFrame(group, data.visual_kind, data.visual_second);
  };

  function addFrame(group, kind, src, asset = '') {
    if (!group?.isConnected || !sources.has(kind) || typeof src !== 'string' || src.length > 131072 ||
        !/^data:image\/jpeg;base64,[A-Za-z0-9+/]+={0,2}$/.test(src)) return;
    if (!strips.has(group)) {
      const row = element('div', 'visual-strip');
      row.setAttribute('role','group');
      row.setAttribute('aria-label', gregalT('visual.title'));
      group.after(row);
      strips.set(group, {row, frames:[]});
    }
    const {row, frames} = strips.get(group);
    if (frames.length >= 18 || frames.some(f => f.src === src)) return;
    const origin = gregalT('visual.' + kind);
    const frame = {src, kind, asset, label:asset ? asset + ' · ' + origin : origin};
    const index = frames.push(frame) - 1;
    const tile = button('', () => show(group, row, frames, index));
    tile.setAttribute('aria-haspopup','dialog');
    const img = image(frame);
    const caption = element('span');
    const order = element('b', '', String(index + 1).padStart(2, '0'));
    const describe = () => {
      const compact = ['android','art','window'].includes(kind) ? gregalT('visual.short.' + kind) : frame.label;
      if (asset) {
        const name = element('bdi', 'visual-asset', asset);
        caption.replaceChildren(order, name);
        tile.title = frame.label;
      } else caption.replaceChildren(order, compact);
      img.alt = frame.label;
      tile.setAttribute('aria-label', gregalT('visual.open') + ' ' + (index + 1) + ' · ' + frame.label);
    };
    describe();
    const follow = row.scrollWidth - row.clientWidth - row.scrollLeft < 12;
    img.onload = () => {
      describeSize(frame, img);
      describe();
      if (!row.isConnected) return;
      if (follow && !row.contains(document.activeElement)) row.scrollLeft = row.scrollWidth;
      if (typeof fixaFinal === 'function') fixaFinal();
    };
    tile.append(img, caption);
    row.append(tile);
  }
})();

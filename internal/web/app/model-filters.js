// Shared by the two chat pickers. A provider is part of the identity, even for nested model IDs.
(function (root) {
  function filter(rows, query, provider, caps) {
    const terms = query.toLowerCase().split(/\s+/).filter(Boolean);
    return rows.filter(row => (!provider || provider === row.prov) &&
      caps.every(key => row.caps[key]) && terms.every(term => row.search.includes(term)));
  }

  function chatRefs({models = {}, kinds = {}}) {
    const refs = [];
    for (const provider of Object.keys(models).sort()) {
      for (const id of new Set(models[provider] || [])) {
        const ref = provider + '/' + id;
        if (id && (kinds[ref] || 'chat') === 'chat') refs.push(ref);
      }
    }
    return refs;
  }

  // Prefer known chat models. Older servers only expose IDs.
  function suggestUnlimited({current = '', unlimited = [], models = {}, kinds = {}}) {
    if (!unlimited.length || unlimited.includes(current.split('/')[0])) return;
    let first;
    for (const provider of unlimited) {
      for (const id of models[provider] || []) {
        const ref = provider + '/' + id;
        if (!id.trim() || (kinds[ref] ? kinds[ref] !== 'chat' : /embed|flux|sdxl|gpt-image|whisper|rerank|tts/i.test(id))) continue;
        if (/qwen|deepseek|glm|kimi/i.test(id)) return ref;
        first ||= ref;
      }
    }
    return first;
  }

  function mount(bar, head, input, rows, redraw, close, refresh, saved = {}) {
    const key = 'gregal_favorite_models';
    const favorites = new Set();
    try {
      const saved = JSON.parse(localStorage.getItem(key));
      if (Array.isArray(saved)) for (const ref of saved) if (typeof ref === 'string') favorites.add(ref);
    } catch {}
    const favorite = row => favorites.has(row.ref || row.sel);
    const en = document.documentElement.lang !== 'ca';
    const counts = new Map(), active = new Set();
    for (const row of rows) counts.set(row.prov, (counts.get(row.prov) || 0) + 1);
    const provider = document.createElement('select');
    provider.setAttribute('aria-label', en ? 'Provider' : 'Proveïdor');
    provider.add(new Option(en ? 'All providers' : 'Tots els proveïdors', ''));
    for (const [name, n] of [...counts].sort(([a],[b]) => a.localeCompare(b))) {
      provider.add(new Option(name + ' · ' + n, name));
    }
    if (counts.size > 1 && counts.has(saved.provider)) provider.value = saved.provider;
    bar.replaceChildren();
    bar.classList.add('model-tools');
    if (counts.size > 1) bar.append(provider);
    const change = () => { redraw(); input.focus({preventScroll:true}); };
    provider.onchange = change;
    const only = document.createElement('button');
    only.type = 'button';
    only.textContent = '★';
    only.className = 'model-stars';
    only.title = en ? 'Favorites' : 'Preferits';
    only.setAttribute('aria-label',only.title);
    only.hidden = !rows.some(favorite);
    only.setAttribute('aria-pressed',String(!only.hidden && !!saved.starred));
    only.onclick = () => {
      only.setAttribute('aria-pressed',String(only.getAttribute('aria-pressed') !== 'true'));
      change();
    };
    bar.append(only);
    for (const [key,label] of [['vision',en?'Vision':'Visió'],['reasoning',en?'Reasoning':'Raona']]) {
      if (!rows.some(row => row.caps[key])) continue;
      const button = document.createElement('button');
      button.type = 'button';
      button.textContent = label;
      if (saved.caps?.includes(key)) active.add(key);
      button.setAttribute('aria-pressed',String(active.has(key)));
      button.onclick = () => {
        if (active.has(key)) active.delete(key); else active.add(key);
        button.setAttribute('aria-pressed',String(active.has(key)));
        change();
      };
      bar.append(button);
    }
    bar.hidden = !rows.length;
    const count = document.createElement('span');
    count.className = 'model-total';
    count.setAttribute('role','status');
    const manage = document.createElement('button');
    manage.type = 'button';
    manage.className = 'model-manage';
    manage.textContent = en ? 'Connections' : 'Connexions';
    manage.onclick = () => { close(); root.toggleProv(true); };
    head.classList.add('model-heading');
    const reload = document.createElement('button');
    reload.type = 'button';
    reload.className = 'model-reload';
    reload.title = en ? 'Refresh models' : 'Actualitza els models';
    reload.setAttribute('aria-label',reload.title);
    reload.textContent = '↻';
    reload.onclick = event => {
      event.stopPropagation();
      refresh(rows.length ? {
        provider: provider.value, starred: only.getAttribute('aria-pressed') === 'true', caps: [...active]
      } : saved);
    };
    head.append(count, reload, manage);
    const wrap = (node,ref) => {
      const line = document.createElement('div');
      line.className = 'model-line';
      const star = document.createElement('button');
      star.type = 'button';
      star.className = 'model-star';
      const paint = () => {
        const on = favorites.has(ref);
        star.setAttribute('aria-pressed',String(on));
        star.textContent = on ? '★' : '☆';
        star.title = (en ? 'Favorite ' : 'Preferit ') + ref;
        star.setAttribute('aria-label',star.title);
      };
      paint();
      star.onclick = e => {
        e.stopPropagation();
        if (favorites.has(ref)) favorites.delete(ref); else favorites.add(ref);
        try { localStorage.setItem(key,JSON.stringify([...favorites])); } catch {}
        paint();
        only.hidden = !rows.some(favorite);
        if (only.getAttribute('aria-pressed') === 'true') {
          if (only.hidden) only.setAttribute('aria-pressed','false');
          change();
        }
      };
      line.append(node,star);
      return line;
    };
    return () => {
      const starred = only.getAttribute('aria-pressed') === 'true';
      const result = filter(starred ? rows.filter(favorite) : rows, input.value, provider.value, [...active]);
      count.textContent = result.length + ' / ' + rows.length;
      return { result, wrap, narrowed: starred || !!(input.value.trim() || provider.value || active.size) };
    };
  }
  if (typeof module !== 'undefined') module.exports = {filter, suggestUnlimited, chatRefs};
  else root.gregalModelFilters = Object.assign(mount, {suggestUnlimited, chatRefs});
})(globalThis);

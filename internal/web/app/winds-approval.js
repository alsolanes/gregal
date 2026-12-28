// One description for the pending list, notifications and inline approval card.
// All fields are plain text. The server alone decides whether an action may run.
(function (root) {
  'use strict';
  root.gregalWindApproval = function describeApproval(a, t, shotHost) {
    function locationOf(path) {
      const full = path.replace(/\\/g, '/');
      const parts = full.split('/');
      const file = parts.pop() || full;
      const folder = parts.join('/');
      const match = /\/gregal\/projectes(?:\/(.*))?$/i.exec(folder);
      const dir = match
        ? [t('Projectes', 'Projects'), match[1]].filter(Boolean).join(' › ')
        : parts.slice(-2).join('/');
      return { file, dir };
    }
    function deletionTarget(command) {
      const quotes = [...command.matchAll(/"([^"]+)"|'([^']+)'/g)];
      const last = quotes.at(-1);
      return last ? last[1] || last[2] : command.split(/\s+/).at(-1);
    }
    const what = String(a.what || '').trim();
    const full = String(a.detail || what);
    if (a.kind === 'skill_save') {
      return {
        q: t('Vols desar aquesta skill?', 'Save this skill?'),
        sub: '',
        preview: { kind: 'skill', main: what, sub: full, brief: what },
      };
    }
    const external = a.name === 'connector' || a.name === 'gh_pr_create' || String(a.name || '').startsWith('mcp_');
    const edit = !external && /^(write|edit|patch)\s+(.+)$/.exec(what);
    if (edit) {
      const { file, dir } = locationOf(edit[2]);
      const q =
        edit[1] === 'write'
          ? t('Vols que escrigui ' + file + '?', 'Shall I write ' + file + '?')
          : t('Vols que modifiqui ' + file + '?', 'Shall I edit ' + file + '?');
      const sub = dir ? t('És a ' + dir + '.', 'It is in ' + dir + '.') : '';
      return { q, sub, preview: { kind: 'doc', main: file, sub: dir, brief: file } };
    }
    function question() {
      if (a.name === 'browser' && full.trimStart().startsWith('{')) {
        return { q: t('Vols que faci aquest pas al navegador?', 'Shall I take this step in the browser?'), sub: what };
      }
      if (external) {
        const q = a.name === 'connector'
          ? t('Vols fer aquesta acció amb el compte connectat?', 'Allow this action on the connected account?')
          : a.name === 'gh_pr_create'
            ? t('Vols obrir aquesta sol·licitud de canvis a GitHub?', 'Open this pull request on GitHub?')
            : t('Vols executar aquesta acció externa?', 'Allow this external action?');
        return { q, sub: a.name === 'gh_pr_create' ? '' : what };
      }
      switch (a.kind) {
        case 'delete': {
          const { file, dir } = locationOf(deletionTarget(what));
          return {
            q: t('Vols que esborri ' + file + '?', 'Shall I delete ' + file + '?'),
            sub: t(
              (dir ? 'És a ' + dir + ', fora' : 'És fora') + ' del projecte. No es podrà desfer.',
              (dir ? 'It is in ' + dir + ', outside' : 'It is outside') +
                ' the project. It cannot be undone.',
            ),
          };
        }
        case 'discard':
          return { q: t('Vols descartar aquests canvis?', 'Discard these changes?'), sub: t('Es pot perdre feina local.', 'Local work may be lost.') };
        case 'credential':
          return { q: t('Vols permetre aquest accés a una credencial?', 'Allow this access to a credential?'), sub: '' };
        case 'browser':
          return { q: t('Vols que faci aquest pas al navegador?', 'Shall I take this step in the browser?'), sub: '' };
        case 'external':
          return { q: t('Vols executar aquesta acció externa?', 'Allow this external action?'), sub: '' };
        case 'install':
          return {
            q: t('Vols que instal·li programari?', 'Shall I install software?'),
            sub: t("Programari nou a l'ordinador.", 'New software on the computer.'),
          };
        case 'download':
          return {
            q: t('Vols que baixi un paquet o un fitxer?', 'Shall I download a package or file?'),
            sub: t("De fora, a l'ordinador.", 'From outside, onto the computer.'),
          };
        case 'system':
          return {
            q: t('Vols que canviï un servei del sistema?', 'Shall I change a system service?'),
            sub: t(
              "Afecta tot l'ordinador, no només el projecte.",
              'It affects the whole computer, not just the project.',
            ),
          };
        case 'publish_public':
          return {
            q: t('Vols que publiqui la web?', 'Shall I publish the site?'),
            sub: t(
              "Serà pública: qualsevol que tingui l'enllaç la veurà.",
              'It will be public: anyone with the link can see it.',
            ),
          };
        case 'public':
          return {
            q: t('Vols que ho posi a internet?', 'Shall I put it on the internet?'),
            sub: t(
              "Qualsevol que tingui l'enllaç hi podrà entrar mentre estigui obert.",
              'Anyone with the link can reach it while it is open.',
            ),
          };
        // Navegador: what ja diu en paraules què farà i on (servidor, BrowserCallText).
        case 'other':
          if (a.name === 'browser')
            return {
              q: t('Vols que faci aquest pas al navegador?', 'Shall I take this step in the browser?'),
              sub: '',
            };
          break;
        case 'push':
          return {
            q: t(
              'Vols que pugi els canvis al remot (git push)?',
              'Shall I push the changes to the remote (git push)?',
            ),
            sub: t(
              'Els veurà tothom qui tingui accés al repositori.',
              'Everyone with access to the repository will see them.',
            ),
          };
        case 'sudo':
          return {
            q: t(
              'Vols que ho executi com a administrador (sudo)?',
              'Shall I run it as administrator (sudo)?',
            ),
            sub: t(
              "Afecta tot l'ordinador, no només el projecte.",
              'It affects the whole computer, not just the project.',
            ),
          };
        // Una regla teva («Pregunta'm abans»): la targeta diu quina.
        case 'rule': {
          const verbs = {
            mail: t('Vols que enviï aquest correu?', 'Shall I send this email?'),
            browser: t(
              'Vols que faci aquest pas al navegador?',
              'Shall I take this step in the browser?',
            ),
            bash: t('Vols que executi aquesta ordre?', 'Shall I run this command?'),
            bash_background: t('Vols que executi aquesta ordre?', 'Shall I run this command?'),
            publish: t('Vols que publiqui la web?', 'Shall I publish the site?'),
            calendar: t('Vols que canviï el calendari?', 'Shall I change the calendar?'),
            remind: t("Vols que programi l'avís?", 'Shall I set the reminder?'),
          };
          const verb = Object.hasOwn(verbs, a.name)
            ? verbs[a.name]
            : t('Vols que ho faci?', 'Shall I do it?');
          return { q: verb, sub: '' };
        }
      }

      return { q: t('Et demana permís', 'Asks for your permission'), sub: '' };
    }
    function preview() {
      const site = a.kind === 'publish_public';
      if (site || /^https?:\/\//i.test(full)) {
        const url = site ? what.replace(/^publish public\s*/, '') : full;
        const main = shotHost(url) || url;
        return { kind: site ? 'site' : 'page', main, sub: url, brief: main };
      }
      return { kind: 'command', main: full, brief: what.length > 60 ? what.slice(0, 59) + '…' : what };
    }
    return { ...question(), preview: preview() };
  };
})(window);

const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const test = require('node:test');
const vm = require('node:vm');

async function loadConvs() {
  const stored = new Map();
  const calls = { opens: 0, resumes: 0, switches: [], views: [] };
  const window = { gregalSession: 'default' };
  const sessions = {
    async open() { calls.opens++; window.gregalSession = 'resumed-1'; },
    async list() { return calls.opens ? [{ id: 'resumed-1' }] : [{ id: 'default' }]; },
    async switchTo(id) { calls.switches.push(id); window.gregalSession = id; },
  };
  window.gregalPanels = { sessions };
  window.gregal = {
    isBusy() { return true; }, state: { cwd: 'C:/project' },
    async api(url) {
      if (url === '/api/resume') { calls.resumes++; return { ok: true, async json() { return { title: 'Old task', msgs: 2, transcript: [] }; } }; }
      return { ok: true, async json() { return []; } };
    },
    sys() {}, activityItem() {}, setView(view) { calls.views.push(view); }, refresh() {},
  };
  const document = {getElementById() {return null;}};
  const context = vm.createContext({
    window, localStorage: {
      getItem(key) { return stored.get(key) || null; },
      setItem(key, value) { stored.set(key, String(value)); },
    },
    document,
  });
  const source = fs.readFileSync(path.join(__dirname, 'convs.js'), 'utf8');
  const mod = new vm.SourceTextModule(source, { context, identifier: 'convs.js' });
  await mod.link(() => { throw new Error('convs.js no hauria de tenir imports'); });
  await mod.evaluate();
  return { convs: mod.namespace.convs, calls, window, document };
}

test('reopening a sidebar conversation reuses its tab and returns to the chat', async () => {
  const { convs, calls } = await loadConvs();
  await convs.obre('sessio-20261019-old');
  await convs.obre('sessio-20261019-old');

  assert.equal(calls.opens, 1);
  assert.equal(calls.resumes, 1);
  assert.deepEqual(calls.switches, ['resumed-1']);
  assert.deepEqual(calls.views, ['agent', 'agent']);
});


test('a known live conversation opens immediately without listing saved files', async () => {
  const {convs,calls,window} = await loadConvs();
  convs.items = [{name:'saved-alpha',live_session:'alpha'}];
  window.gregalPanels.sessions._lastList = [{id:'alpha',conversation:'saved-alpha'}];
  convs.load = () => {throw new Error('unnecessary disk/network refresh');};
  await convs.obre('saved-alpha');
  assert.deepEqual(calls.switches,['alpha']);
  assert.equal(calls.resumes,0);
});


test('live session state clears a stale working badge from the saved list', async () => {
  const {convs,document} = await loadConvs();
  const box={innerHTML:'',querySelectorAll(){return [];}};
  document.getElementById=id=>id==='convs'?box:null;
  convs.items=[{name:'saved-alpha',live_session:'alpha',live_busy:true}];
  convs.updateLiveSessions([{id:'alpha',busy:false}]);
  assert.doesNotMatch(box.innerHTML,/conv-live-state busy/);
  convs.updateLiveSessions([{id:'alpha',busy:true}]);
  assert.match(box.innerHTML,/conv-live-state busy/);
});

test('a working badge disappears when its session is gone from the live list (finished, closed or server restarted)', async () => {
  const {convs,document} = await loadConvs();
  const box={innerHTML:'',querySelectorAll(){return [];}};
  document.getElementById=id=>id==='convs'?box:null;
  // La llista desada es va carregar mentre tres converses treballaven.
  convs.items=[
    {name:'web',live_session:'old-1',live_busy:true},
    {name:'word',live_session:'old-2',live_busy:true},
    {name:'com-anem',live_session:'live-1',live_busy:true},
  ];
  convs.draw();
  assert.equal((box.innerHTML.match(/conv-live-state busy/g)||[]).length,3);
  // Després del reinici només en queda una de viva i treballant; les altres no hi són.
  convs.updateLiveSessions([{id:'default',busy:false},{id:'live-1',conversation:'com-anem',busy:true}]);
  assert.equal((box.innerHTML.match(/conv-live-state busy/g)||[]).length,1);
  assert.match(box.innerHTML,/data-name="com-anem"[^>]*>[^]*?conv-live-state busy/);
  // Sense cap sessió viva (servidor acabat d'arrencar), cap etiqueta.
  convs.updateLiveSessions([]);
  assert.doesNotMatch(box.innerHTML,/conv-live-state busy/);
});

test('a conversation running in a session the sidebar did not know about still shows working', async () => {
  const {convs,document} = await loadConvs();
  const box={innerHTML:'',querySelectorAll(){return [];}};
  document.getElementById=id=>id==='convs'?box:null;
  convs.items=[{name:'saved-beta'}];
  convs.updateLiveSessions([{id:'mobile',conversation:'saved-beta',busy:true}]);
  assert.match(box.innerHTML,/conv-live-state busy/);
  convs.updateLiveSessions([{id:'mobile',conversation:'saved-beta',busy:false}]);
  assert.doesNotMatch(box.innerHTML,/conv-live-state busy/);
});

test('registered folders remain visible without saved conversations and reopen after loading', async () => {
  const {convs,document,window} = await loadConvs();
  const projectBox={innerHTML:'',querySelectorAll(){return [];}};
  const conversationBox={innerHTML:'',querySelectorAll(){return [];}};
  document.getElementById=id=>id==='convs'?conversationBox:id==='projectList'?projectBox:null;
  window.gregal.api=async url=>({ok:true,async json(){return url==='/api/workspaces'?{workspaces:[{name:'Empty project',path:'C:/empty'}]}:[];}});
  await convs.load();
  assert.match(projectBox.innerHTML,/Empty project/);
  assert.match(projectBox.innerHTML,/data-path="C:\/empty"/);
  assert.doesNotMatch(conversationBox.innerHTML,/sidebar-project/);
});

test('project conversation creation passes its own folder and returns to chat', async () => {
  const {convs,window,calls}=await loadConvs();
  const folders=[];
  window.gregalPanels.sessions.open=async cwd=>folders.push(cwd);
  await convs.newProjectConversation('C:/other-project');
  assert.deepEqual(folders,['C:/other-project']);
  assert.deepEqual(calls.views,['agent']);
  assert.ok(convs.projectExpanded('C:/other-project'));
});


test('a conversation whose folder is gone explains instead of trying to open', async () => {
  const { convs, calls, window } = await loadConvs();
  const said = [];
  window.gregal.sys = text => said.push(text);
  convs.items = [{ name: 'old', workspace: 'C\projecte', missing: true }];
  await convs.obre('old');
  assert.equal(calls.resumes, 0);
  assert.equal(calls.opens, 0);
  assert.match(said[0], /C\projecte/);
});

test('clicking a project expands its conversations underneath and collapses them again', async () => {
  const { convs, document } = await loadConvs();
  convs.items = [{ name: 'one', workspace: '/c/p', title: 'First task', msgs: 2 }];
  convs.projects = [{ name: 'P', path: '/c/p' }];
  const open = { dataset: { path: '/c/p' }, onclick: null };
  const projects = { innerHTML: '', insertAdjacentHTML() {}, querySelectorAll(sel) { return sel === '.project-open' ? [open] : []; } };
  const conversations = { innerHTML: '', querySelectorAll() { return []; } };
  document.getElementById = id => id === 'convs' ? conversations : id === 'projectList' ? projects : null;

  convs.draw();
  assert.match(projects.innerHTML, /aria-expanded="false"/);
  assert.doesNotMatch(projects.innerHTML, /project-conversations/);

  open.onclick();
  assert.match(projects.innerHTML, /aria-expanded="true"/);
  assert.match(projects.innerHTML, /class="project-conversations"/);
  assert.match(projects.innerHTML, /First task/);
  assert.ok(convs.projectExpanded('/c/p'));

  open.onclick();
  assert.match(projects.innerHTML, /aria-expanded="false"/);
  assert.doesNotMatch(projects.innerHTML, /project-conversations/);
});

test('the expanded current project keeps its conversations only underneath', async () => {
  const { convs, document } = await loadConvs();
  convs.items = [{ name: 'one', workspace: 'C:/project', title: 'First task', msgs: 2 }];
  // És el projecte d'ara (state.cwd): surt desplegat sense que ningú el toqui.
  convs.projects = [{ name: 'project', path: 'C:/project' }];
  const projects = { innerHTML: '', insertAdjacentHTML() {}, querySelectorAll() { return []; } };
  const conversations = { innerHTML: '', querySelectorAll() { return []; } };
  document.getElementById = id => id === 'convs' ? conversations : id === 'projectList' ? projects : null;

  convs.draw();
  // Un redibuix (canvi d'idioma, un torn que acaba) no ha de plegar el projecte.
  convs.draw();
  assert.match(projects.innerHTML, /class="project-conversations"/);
  assert.match(projects.innerHTML, /First task/);
  assert.doesNotMatch(conversations.innerHTML, /First task/);
});

test('a conversation that finishes while another one is open is marked unread until opened', async () => {
  const {convs,document} = await loadConvs();
  const box={innerHTML:'',querySelectorAll(){return [];}};
  document.getElementById=id=>id==='convs'?box:null;
  convs.items=[{name:'a',live_session:'alpha'},{name:'b',live_session:'beta'}];
  convs.setActiveName('a');
  convs.updateLiveSessions([{id:'alpha',conversation:'a',busy:false},{id:'beta',conversation:'b',busy:true}]);
  assert.match(box.innerHTML,/conv-live-state busy/);
  assert.doesNotMatch(box.innerHTML,/class="conv-unread"/);
  convs.updateLiveSessions([{id:'alpha',conversation:'a',busy:false},{id:'beta',conversation:'b',busy:false}]);
  assert.match(box.innerHTML,/class="conv-unread"/);
  convs.setActiveName('b');
  assert.doesNotMatch(box.innerHTML,/class="conv-unread"/);
});

test('a saved list that arrives after a tab switch does not mark the old tab as open', async () => {
  const {convs,window,document} = await loadConvs();
  document.getElementById=()=>null;
  let answer;
  window.gregal.api = url => url === '/api/sessions'
    ? new Promise(resolve => { answer = resolve; })
    : Promise.resolve({ok:true, async json() { return {}; }});
  window.gregalSession = 'alpha';
  const loading = convs.load();
  // Mentre la petició és en camí, la persona canvia a la pestanya beta.
  window.gregalSession = 'beta';
  convs._liveSessions = [{id:'beta',conversation:'saved-beta'}];
  convs.setActiveName('saved-beta');
  answer({ok:true, async json() { return [{name:'saved-alpha',current:true},{name:'saved-beta'}]; }});
  await loading;
  assert.equal(convs._activeName,'saved-beta');
  assert.deepEqual(convs.items.filter(c => c.current).map(c => c.name),['saved-beta']);
});

test('a session the server reports as waiting shows «needs input» even without the local event', async () => {
  const {convs,document} = await loadConvs();
  const box={innerHTML:'',querySelectorAll(){return [];}};
  document.getElementById=id=>id==='convs'?box:null;
  convs.items=[{name:'b',live_session:'beta'}];
  convs.updateLiveSessions([{id:'beta',conversation:'b',busy:true,waiting:true}]);
  assert.match(box.innerHTML,/conv-live-state waiting/);
  convs.updateLiveSessions([{id:'beta',conversation:'b',busy:true,waiting:false}]);
  assert.doesNotMatch(box.innerHTML,/conv-live-state waiting/);
  assert.match(box.innerHTML,/conv-live-state busy/);
});

test('new drafts are reachable, escaped, filterable and never mark the old conversation current',async()=>{
  const {convs,window,document}=await loadConvs();
  const box={hidden:true,innerHTML:''};
  const tabs=window.gregalPanels.sessions;
  tabs.current='beta';
  tabs.drafts=()=>({beta:'<draft> working'});
  tabs.hasUnsent=id=>id==='beta';
  document.getElementById=id=>id==='sessionDrafts'?box:null;
  convs.items=[{name:'saved',current:true,live_session:'default'}];
  convs._activeName='saved';
  convs.updateLiveSessions([{id:'default',conversation:'saved'},{id:'beta',project:'Tramuntana'}]);
  convs.setActiveBySession('beta');
  assert.equal(convs.items[0].current,false);
  assert.equal(box.hidden,false);
  assert.match(box.innerHTML,/&lt;draft&gt; working/);
  assert.match(box.innerHTML,/aria-current="true"/);
  assert.doesNotMatch(box.innerHTML,/data-session="default"/);
  convs.filtre='other project';convs.draw();
  assert.equal(box.hidden,true);
  convs.filtre='';
  convs.updateLiveSessions([{id:'default',conversation:'saved'},{id:'beta',conversation:'sent'}]);
  assert.equal(box.hidden,true);
});

test('a late conversation title repaints the list without a session switch or an extra fetch', async () => {
  const { convs } = await loadConvs();
  let draws = 0;
  convs.draw = () => { draws++; };
  convs.items = [{ name: 'abc', title: 'Torna-hi' }, { name: 'other', title: 'Custom' }];
  const live = { id: 'tab', conversation: 'abc', title: 'Custom tab' };
  convs.updateLiveSessions([live]);
  assert.equal(convs.items[0].title, 'Torna-hi');
  live.conversation_title = 'Menú del novembre';
  convs.updateLiveSessions([live]);
  convs.updateLiveSessions([live]);
  assert.equal(convs.items[0].title, 'Menú del novembre');
  assert.equal(convs.items[1].title, 'Custom');
  assert.equal(draws, 2);
});

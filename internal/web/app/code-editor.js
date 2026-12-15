import * as C from './vendor/editor.min.js';
import {fileLanguage} from './code-model.js';

const t=C.tags;
const style=C.HighlightStyle.define([
 {tag:[t.keyword,t.modifier,t.operatorKeyword],color:'var(--cx-key)',fontWeight:550},
 {tag:[t.string,t.special(t.string),t.regexp,t.url],color:'var(--cx-string)'},
 {tag:[t.function(t.variableName),t.function(t.propertyName),t.labelName],color:'var(--cx-function)'},
 {tag:[t.number,t.bool,t.null,t.atom,t.constant(t.name)],color:'var(--cx-number)'},
 {tag:[t.definition(t.typeName),t.typeName,t.className,t.tagName,t.namespace],color:'var(--cx-type)'},
 {tag:[t.comment,t.meta,t.processingInstruction],color:'var(--cx-note)',fontStyle:'italic'},
 {tag:t.heading,color:'var(--cx-function)',fontWeight:'bold'},
 {tag:t.strong,fontWeight:'bold'},{tag:t.emphasis,fontStyle:'italic'},
 {tag:t.link,color:'var(--cx-function)',textDecoration:'underline'},
 {tag:t.invalid,textDecoration:'underline wavy var(--cx-remove)'}
]);
const langs=new Map();
function language(path){
  const {mode,ext}=fileLanguage(path);
  const parser=C[mode];
  if(!parser)return [];
  if(!langs.has(ext)){
    const value=mode==='javascript'||mode==='typescript'?C.javascript({jsx:ext.endsWith('x'),typescript:mode==='typescript'}):
      typeof parser==='function'?parser():C.StreamLanguage.define(parser);
    langs.set(ext,value);
  }
  return langs.get(ext);
}
const ca={
  'Go to line':'Ves a la línia',go:'Ves-hi',Find:'Cerca',Replace:'Substitueix',next:'Següent',previous:'Anterior',
  all:'Tot','match case':'Majúscules',regexp:'Expressió regular','by word':'Paraula sencera',
  replace:'Substitueix','replace all':'Substitueix-ho tot',close:'Tanca',
  'current match':'Coincidència','on line':'a la línia','Select all matches':'Selecciona totes les coincidències',
  'Selection deleted':'Selecció suprimida','Fold line':'Plega la línia','Unfold line':'Desplega la línia',
  unfold:'Desplega','$ unchanged lines':'$ línies sense canvis','$ more lines':'$ línies més','replaced $ matches':'$ coincidències substituïdes'
};
function basics(path,readOnly){
  const lang=document.documentElement.lang;
  return [
    language(path),C.syntaxHighlighting(style),C.lineNumbers(),C.highlightSpecialChars(),
    C.EditorState.phrases.of(lang==='ca'?ca:{}),C.EditorState.tabSize.of(4),
    C.EditorView.contentAttributes.of({'aria-label':path,'aria-multiline':'true','aria-readonly':String(readOnly),spellcheck:'false',autocapitalize:'off'}),
    readOnly?[C.EditorState.readOnly.of(true),C.EditorView.editable.of(false),C.EditorView.contentAttributes.of({tabindex:'0'})]:[]
  ];
}

const current=()=>document.documentElement.lang;
const wrap=new C.Compartment();
export function editor(parent,tab,actions){
  const readOnly=!tab.revision;
  const wrapped=()=>tab.wrap?C.EditorView.lineWrapping:[];
  const extensions=[
    ...basics(tab.path,readOnly),wrap.of(wrapped()),
    C.foldGutter(),C.drawSelection(),C.bracketMatching(),C.highlightActiveLineGutter(),C.highlightActiveLine(),
    C.search({top:true}),C.highlightSelectionMatches(),C.rectangularSelection(),
    readOnly?[]:[C.history(),C.dropCursor(),C.indentOnInput(),C.closeBrackets(),C.autocompletion()],
    C.keymap.of([
      {key:'Mod-s',run:()=>{actions.save();return true}},
      {key:'Mod-Enter',run:()=>{actions.mention();return true}},
      {key:'Mod-g',run:C.gotoLine},
      ...(readOnly?[]:[...C.completionKeymap,...C.closeBracketsKeymap,C.indentWithTab,...C.historyKeymap]),
      ...C.defaultKeymap,...C.searchKeymap,...C.foldKeymap,
    ]),
    C.EditorView.updateListener.of(update=>{
      if(update.docChanged)tab.dirty=!!tab.fresh||!update.state.doc.eq(tab.original);
      if(update.selectionSet||update.docChanged)actions.change(tab);
    })
  ];
  // Closures refer to the buffer and the workspace, never to the old DOM.
  let state=tab.state;
  if(!state||tab.lang!==current()||tab.readOnly!==readOnly){
    if(state&&tab.readOnly===readOnly)state=state.update({effects:C.StateEffect.reconfigure.of(extensions)}).state;
    else state=C.EditorState.create({doc:state?.doc??tab.format.text,extensions});
    tab.lang=current();
    tab.readOnly=readOnly;
  }
  tab.original??=state.doc;
  const view=new C.EditorView({state,parent});
  if(tab.scroll){
    view.scrollDOM.scrollTop=tab.scroll.y;
    view.scrollDOM.scrollLeft=tab.scroll.x;
  }
  return {
    destroy(){
      tab.state=view.state;
      tab.scroll={x:view.scrollDOM.scrollLeft,y:view.scrollDOM.scrollTop};
      view.destroy();
    },
    doc:()=>view.state.doc,
    replace(text){
      view.dispatch({changes:{from:0,to:view.state.doc.length,insert:text},userEvent:'input.merge'});
    },
    undo:()=>C.undo(view),redo:()=>C.redo(view),
    search:()=>C.openSearchPanel(view),go:()=>C.gotoLine(view),focus:()=>view.focus(),
    wrap(){
      tab.wrap=!tab.wrap;
      view.dispatch({effects:wrap.reconfigure(wrapped())});
    },
    range(start,end=start){
      const doc=view.state.doc;
      if(!Number.isInteger(start)||start<1||start>doc.lines)return;
      const selection=C.EditorSelection.range(doc.line(start).from,doc.line(Math.min(doc.lines,Math.max(start,end))).to);
      view.dispatch({selection,effects:C.EditorView.scrollIntoView(selection,{y:'center'})});
      view.focus();
    },
    selection(needText=false){
      const {state}=view,{from,to,head}=state.selection.main;
      const line=state.doc.lineAt(head);
      return {
        line:line.number,column:head-line.from+1,length:to-from,
        selection:needText&&to-from<=32000?state.sliceDoc(from,to):'',
        start:state.doc.lineAt(from).number,end:state.doc.lineAt(Math.max(from,to-1)).number,
        undo:C.undoDepth(state)>0,redo:C.redoDepth(state)>0
      };
    }
  };
}

export function comparison(parent,path,original,next){
  const view=new C.EditorView({
    parent,
    doc:next,
    extensions:[
      ...basics(path,true),C.EditorView.lineWrapping,
      C.unifiedMergeView({original,mergeControls:false,collapseUnchanged:{margin:4,minSize:8},diffConfig:{scanLimit:350,timeout:140}}),
      C.keymap.of(C.searchKeymap)
    ]
  });
  const result=C.getChunks(view.state);
  return {count:result?.chunks?.length??0,destroy:()=>view.destroy()};
}

// Offer a three-way merge only for edits on separate source lines. An
// ambiguous hunk or an expensive comparison falls back to manual resolution.
// This function returns text for a draft. It never writes to the filesystem.
export function mergeSeparate(base,draft,disk){
  if(base===disk)return draft;
  if(draft===base||draft===disk)return disk;
  const changes=[];
  for(const [side,text] of [draft,disk].entries()){
    const areas=C.diff(base,text,{scanLimit:350,timeout:120});
    if(areas.length>2000)return null;
    for(const a of areas){
      changes.push({side,from:a.fromA,to:a.toA,insert:text.slice(a.fromB,a.toB)});
    }
  }
  changes.sort((a,b)=>a.from-b.from||a.to-b.to);
  const fragments=[];
  let previous,from=0;
  for(const change of changes){
    if(previous&&previous.side!==change.side){
      if(previous.from===change.from&&previous.to===change.to&&previous.insert===change.insert)continue;
      if(change.from<=previous.to||!base.slice(previous.to,change.from).includes('\n'))return null;
    }
    if(change.from<from)return null;
    fragments.push(base.slice(from,change.from),change.insert);
    from=change.to;previous=change;
  }
  fragments.push(base.slice(from));
  return fragments.join('');
}

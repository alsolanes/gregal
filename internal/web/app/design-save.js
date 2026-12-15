import { sameDesign } from './design-pages.js';

// One queue for the open, explicitly enrolled gallery project. New snapshots
// replace the pending one. Never run two writes against the same revision.
export function saveQueue({save,notify=()=>{},delay=2200}) {
  let link,desired,flight,timer,problem;
  const dirty=()=>!!link&&(!!flight||!sameDesign(desired?.doc,link.saved));
  const state=()=>problem?'failed':flight?'saving':!link?'off':dirty()?'pending':'saved';
  const deferred=()=>{
    clearTimeout(timer);
    if(link&&!flight&&!problem&&dirty())timer=setTimeout(flush,delay);
  };
  function enable(project) {
    if(dirty()||!project?.id||!project.saved)return false;
    link=project;desired={doc:project.saved};problem=null;
    notify();
    return true;
  }
  function disable(){
    if(flight)return false;
    clearTimeout(timer);
    link=desired=problem=null;
    notify();
    return true;
  }
  function update(project,doc,assets){
    if(!link||link!==project||doc===desired.doc)return;
    const was=state();
    desired={doc,assets};
    deferred();
    if(state()!==was)notify();
  }
  async function flush(){
    clearTimeout(timer);
    if(!link||!dirty())return true;
    if(problem)return false;
    if(flight)return flight;
    const run=async()=>{
      try{
        while(!sameDesign(desired.doc,link.saved)) {
          const {doc,assets}=desired;
          const item=await save(link,doc,assets);
          if(!item?.revision||item.id!==link.id)throw Error('revision');
          link.revision=item.revision;
          link.saved=doc;
        }
        return true;
      }catch(e){problem=e||Error('save');return false;}
    };
    flight=Promise.resolve().then(run).finally(()=>{flight=null;notify();});
    notify();
    return flight;
  }
  return {enable,disable,update,flush,state,dirty,
    enabled:project=>!!link&&link===project,
    get error(){return problem;},
  };
}

export function createArticleSaveBarrier() {
  let blocked=false
  const active=new Set<Promise<unknown>>()
  return {
    get blocked(){return blocked},
    trackSave<T>(promise:Promise<T>):Promise<T>{active.add(promise);return promise.finally(()=>active.delete(promise))},
    async prepareGeneration():Promise<void>{blocked=true;await Promise.allSettled([...active])},
    markExplicitSaveSucceeded(){blocked=false},
  }
}

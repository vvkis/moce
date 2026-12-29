import { callTool } from "@/lib/api"
import { isDesktop } from "@/lib/utils"

async function browserDraft<T>(draft?:T):Promise<T | null> {
  return new Promise((resolve,reject)=>{
    const open=indexedDB.open("moce",1)
    open.onupgradeneeded=()=>open.result.createObjectStore("drafts")
    open.onerror=()=>reject(open.error)
    open.onsuccess=()=>{
      const db=open.result
      const tx=db.transaction("drafts",draft?"readwrite":"readonly")
      const store=tx.objectStore("drafts")
      const req=draft?store.put(draft,"workspace"):store.get("workspace")
      tx.oncomplete=()=>{db.close();resolve(draft ?? req.result ?? null)}
      tx.onabort=()=>{db.close();reject(tx.error)}
    }
  })
}
export const restoreDraft=<T>()=>isDesktop()?callTool<T|null>("txt2epub","loadWorkspace",{}):browserDraft<T>()
let pending=Promise.resolve()
export function saveDraft<T extends object>(draft:T) {
  const save=async()=>{if(isDesktop()) await callTool("txt2epub","saveWorkspace",draft)
    else await browserDraft(draft)}
  pending=pending.then(save,save)
  return pending
}

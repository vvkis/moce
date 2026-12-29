import { useEffect, useMemo, useState } from "react"
import { callTool } from "@/lib/api"
import { errorMessage } from "@/lib/utils"
import type { ProbeResult, TocEdit } from "@/lib/types"
import { applyTocEdits } from "./toc"

type Options = Record<string, unknown>
type Settings = { options: Options; change: (patch: Options) => void }
type Source = { name: string; path?: string; dataBase64?: string; encoding: string; probe?: ProbeResult; tocEdits: Record<number, TocEdit> }
type Page = { title: string; before: string[] | null; after: string[] | null }
const small = "rounded-md border border-line bg-white px-2 py-1 text-xs text-ink hover:border-ink/40 disabled:opacity-40"
const themes = { 白纸: ["#fff", "#24211f"], 护眼: ["#e8efdf", "#253827"], 夜间: ["#20232b", "#d6d5d0"] }
const presets = [
  { name: "默认", min: 120, mode: "reader", gap: 0 },
  { name: "中文网文", min: 130, mode: "compact", gap: 0 },
  { name: "舒适阅读", min: 150, mode: "custom", gap: 0.25 },
  { name: "Calibre TXT", min: 120, mode: "calibre", gap: 1 },
  { name: "阅读器原生", min: 0, mode: "reader", gap: 0 },
]

export function Styles({ options, change }: Settings) {
  return <div className="flex flex-wrap items-center gap-1.5 text-xs">
    <span className="mr-1 text-muted">版式</span>
    {presets.map(p => {
      const active = options.minLineHeight === p.min && !options.lineHeight && options.paragraphMode === p.mode &&
        (p.mode !== "custom" || options.paragraphEm === p.gap) && options.indentEm === 2 && !options.baseFontSize && !options.marginPercent
      return <button key={p.name} type="button" aria-pressed={active}
        className={active ? "rounded-md border border-ink bg-ink px-2 py-1 text-white" : small}
        onClick={() => change({minLineHeight:p.min, lineHeight:0, paragraphMode:p.mode, paragraphEm:p.gap, indentEm:2, baseFontSize:0, marginPercent:0})}>{p.name}</button>
    })}
  </div>
}

export function Reading({job, index, select, options, change, close, detectKey}: Settings & {
  job: Source; index: number; select: (n: number) => void; close: () => void; detectKey: string
}) {
  const [device, setDevice] = useState("手机")
  const [theme, setTheme] = useState<keyof typeof themes>("白纸")
  const [compare, setCompare] = useState(false)
  const [page, setPage] = useState<Page>()
  const [error, setError] = useState("")
  const items = useMemo(() => applyTocEdits(job.probe?.entries ?? [], job.tocEdits).items, [job.probe, job.tocEdits])
  const pos = Math.max(0, items.findIndex(item => item.origIndex === index))
  const {name, path, dataBase64, encoding, tocEdits, probe} = job
  useEffect(() => {
    let current = true
    setError("")
    setPage(undefined)
    const timer = setTimeout(() => {
      callTool<Page>("txt2epub", "preview", {name, path, dataBase64, encoding, options, sourceKey: probe?.sourceKey,
        previewIndex: pos, tocEdits: Object.values(tocEdits)})
        .then(v => { if (current) setPage(v) })
        .catch(e => { if (current) setError(errorMessage(e)) })
    }, 120)
    return () => {current = false; clearTimeout(timer)}
  }, [name, path, dataBase64, encoding, detectKey, pos, tocEdits, probe])
  const height = Math.max(Number(options.lineHeight), Number(options.minLineHeight)/100)
  const gap = options.paragraphMode === "custom" ? Number(options.paragraphEm) : options.paragraphMode === "calibre" ? 1 : 0
  const [background, color] = themes[theme]
  const controls = [
    ["minLineHeight","最低行高 %",300,5],["lineHeight","行距 ×",3,.05],["baseFontSize","字号 pt",36,1],
    ["indentEm","缩进 em",8,.5],["paragraphEm","段距 em",3,.05],
  ] as const
  const pairs = useMemo(() => {
    const before = page?.before ?? [], after = page?.after ?? []
    return { before, after, original: new Set(before), formatted: new Set(after) }
  },[page])
  return <section aria-label="正文预览" className="scroll-mt-3 scroll-mb-20 space-y-3 rounded-xl border border-line bg-white p-4 shadow-card">
    <div className="flex flex-wrap items-center gap-2">
      <h2 className="mr-auto text-sm font-semibold">正文预览</h2>
      <select className={small+" max-w-48"} aria-label="预览章节" value={pos} onChange={e => select(items[Number(e.target.value)].origIndex)}>
        {items.map((v,i) => <option key={v.origIndex} value={i}>{v.entry.title}</option>)}
      </select>
      <button className={small} disabled={!pos} onClick={() => select(items[pos-1].origIndex)}>上一章</button>
      <button className={small} disabled={pos+1>=items.length} onClick={() => select(items[pos+1].origIndex)}>下一章</button>
      <button className={small} onClick={close}>收起预览</button>
    </div>
    <Styles options={options} change={change}/>
    <div className="grid grid-cols-3 gap-2 sm:grid-cols-5">
      {controls.map(([key,label,max,step]) => <label className="text-xs text-muted" key={key}>{label}
        <input className={small+" mt-1 block w-full"} type="number" min="0" max={max} step={step}
          value={key==="paragraphEm" ? gap : Number(options[key])}
          onChange={e=>change({[key]:Number(e.target.value),...(key==="paragraphEm"?{paragraphMode:"custom"}:{})})}/>
      </label>)}
    </div>
    <div className="flex flex-wrap items-center gap-2 text-xs">
      <select className={small} aria-label="模拟设备" value={device} onChange={e=>setDevice(e.target.value)}><option>手机</option><option>Kindle</option></select>
      <select className={small} aria-label="阅读背景" value={theme} onChange={e=>setTheme(e.target.value as keyof typeof themes)}>{Object.keys(themes).map(t=><option key={t}>{t}</option>)}</select>
      <label className="flex items-center gap-1"><input type="checkbox" checked={compare} onChange={e=>setCompare(e.target.checked)}/>对照原文</label>
      <span className="ml-auto text-muted">行高 {height ? Math.round(height*100)+"%" : "随阅读器"} · 段距 {options.paragraphMode==="reader"?"随阅读器":gap+"em"}</span>
    </div>
    {page ? <div className={"grid gap-2 rounded-lg bg-paper-deep p-2 "+(compare?"sm:grid-cols-2":"")}>
      {([...(compare?[true]:[]),false]).map(raw => <div className="min-w-0" key={String(raw)}>
        {compare && <div className="pb-1 text-center text-xs text-muted">{raw?"清理前":"排版后"} · {(raw?pairs.before:pairs.after).length} 段</div>}
        <article key={pos} style={{background,color,maxWidth:device==="手机"?375:620, fontSize:raw?16:(Number(options.baseFontSize)||12)*4/3,
          lineHeight:raw?1.5:height||"normal",padding:raw||!options.marginPercent?18:String(options.marginPercent)+"%"}}
          className="mx-auto h-96 overflow-auto break-words rounded-md text-justify font-serif">
          <h3 style={{fontSize:"1.5em",textAlign:"center",margin:"1em 0 1.5em"}}>{page.title}</h3>
          {(raw?pairs.before:pairs.after).map((v,i)=><p key={i} style={{textIndent:(raw?0:Number(options.indentEm))+"em",margin:raw?"0":gap+"em 0",
            background:compare&&!(raw?pairs.formatted:pairs.original).has(v)?raw?"#ee846640":"#76bc8c40":undefined}}>{v||"\u00a0"}</p>)}
          {!pairs.after.length&&<div className="text-center text-xs">此目录项没有正文</div>}
        </article>
      </div>)}
    </div> : <div className="p-6 text-center text-xs text-muted">{error||"正在读取本章…"}</div>}
    <p className="text-[11px] text-muted">纯文本模拟，随阅读器的段距按 0 预览。设备字体与微信读书的覆盖样式可能改变实际效果。{compare?"橙色为原文独有段落，绿色为排版后独有段落。":""}</p>
  </section>
}

export const cleanDefaults = {cleanAds:false,cleanLinks:false,cleanGroups:false,cleanMeta:false,cleanSpaces:false,punct:"keep",find:"",replace:""}
export function Cleaning({options,change}:Settings) {
  const [undo,setUndo]=useState<Options>()
  function apply(patch:Options){
    setUndo(Object.fromEntries(Object.keys(cleanDefaults).map(k=>[k,options[k]])))
    change(patch)
  }
  const toggles=[["cleanAds","过滤常见广告行"],["cleanLinks","清除网址"],["cleanGroups","过滤加群信息"],["cleanMeta","移除重复书名和作者"],["cleanSpaces","合并连续空格"]]
  return <details className="my-3 rounded-lg border border-line p-3 text-xs text-ink">
    <summary className="cursor-pointer font-medium">正文清理 · {Object.keys(cleanDefaults).some(k=>options[k]!==cleanDefaults[k as keyof typeof cleanDefaults])?"已启用":"按需开启"}</summary>
    <p className="my-2 leading-5 text-muted">仅影响导出副本。建议先在正文预览中勾选「对照原文」。改写的段落会失去行内样式，含图段落跳过清理。</p>
    <div className="flex flex-wrap gap-3">
      {toggles.map(([k,v])=><label key={k} className="flex items-center gap-1"><input type="checkbox" checked={!!options[k]} onChange={e=>apply({[k]:e.target.checked})}/>{v}</label>)}
      <select className={small} aria-label="标点转换" value={String(options.punct)} onChange={e=>apply({punct:e.target.value})}>
        <option value="keep">保留原标点</option><option value="full">常用标点转全角</option><option value="half">常用标点转半角</option>
      </select>
    </div>
    <div className="my-3 grid gap-2 sm:grid-cols-2">
      <input className={small} aria-label="清理正则" placeholder="逐段查找（RE2 正则）" value={String(options.find)} onChange={e=>apply({find:e.target.value})}/>
      <input className={small} aria-label="替换为" placeholder="替换为，留空即删除" value={String(options.replace)} onChange={e=>apply({replace:e.target.value})}/>
    </div>
    <button className={small} disabled={!undo} onClick={()=>{if(undo)change(undo);setUndo(undefined)}}>撤销上次清理设置</button>
    <button className={small+" ml-2"} onClick={()=>apply(cleanDefaults)}>关闭全部清理</button>
  </details>
}

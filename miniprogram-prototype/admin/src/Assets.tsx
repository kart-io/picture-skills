import { useEffect, useState } from 'react'
import { FileAudio, Image as ImageIcon, Plus, Trash2, UploadCloud } from 'lucide-react'
import { api, query } from './api'
import { can } from './navigation'
import { dateLabel } from './format'
import { uploadBatch } from './uploadBatch.mjs'
import { queryChanged } from './listQuery.mjs'
import type { AdminUser, Asset } from './types'

export function Assets({ user, onError }: { user: AdminUser; onError: (message: string) => void }) {
  const [assets, setAssets] = useState<Asset[]>([])
  const [page, setPage] = useState(1)
  const [total, setTotal] = useState(0)
  const [type, setType] = useState('')
  const [busy, setBusy] = useState(false)
  const [loading, setLoading] = useState(true)
  const [version, setVersion] = useState(0)
  useEffect(() => {
    let current = true
    api<Asset[]>(`/assets${query({ page, page_size: 24, type })}`)
      .then(result => { if (current) { setAssets(result.data || []); setTotal(result.pagination?.total || 0) } })
      .catch(err => { if (current) onError(err.message) })
      .finally(() => { if (current) setLoading(false) })
    return () => { current = false }
  }, [page, type, version, onError])
  async function uploadFiles(files: FileList | null) {
    if (!files?.length) return
    setBusy(true)
    try {
      const results = await uploadBatch(Array.from(files), async file => {
        const body = new FormData(); body.append('type', file.type.startsWith('audio/') ? 'audio' : 'image'); body.append('file', file)
        await api<Asset>('/asset', { method: 'POST', body })
      })
      const uploaded = results.filter(result => result.ok).length
      const failures = results.filter(result => !result.ok).map(result => `${result.file.name}：${result.error instanceof Error ? result.error.message : '上传失败'}`)
      if (uploaded > 0) { setLoading(true); setPage(1); setVersion(value => value + 1) }
      if (failures.length) onError(`已上传 ${uploaded} 个，失败 ${failures.length} 个：${failures.join('；')}`)
    } catch (err) { onError(err instanceof Error ? err.message : '上传失败') }
    finally { setBusy(false) }
  }
  async function remove(asset: Asset) {
    if (!window.confirm(`确定删除素材 ${asset.name} 吗？正在使用的素材不能删除。`)) return
    try { await api<void>(`/asset?id=${encodeURIComponent(asset.id)}`, { method: 'DELETE' }); setLoading(true); setVersion(value => value + 1) }
    catch (err) { onError(err instanceof Error ? err.message : '删除失败') }
  }
  function changeFilter(nextType: string) {
    if (!queryChanged({ type, page }, { type: nextType, page: 1 })) return
    setLoading(true)
    setType(nextType)
    setPage(1)
  }
  return <><div className="page-heading"><div><span className="eyebrow">MEDIA / 素材库</span><h1>素材库</h1><p>管理绘本封面、正文插图与朗读音频。</p></div>{can(user, 'assets:write') && <label className="button primary file-button"><Plus size={18}/>{busy ? '上传中…' : '上传素材'}<input type="file" multiple accept="image/png,image/jpeg,image/webp,audio/mpeg,audio/aac" disabled={busy} onChange={event => { void uploadFiles(event.target.files); event.target.value = '' }}/></label>}</div>
    <section className="surface asset-surface"><div className="list-toolbar"><div className="segmented"><button className={!type ? 'selected' : ''} onClick={() => changeFilter('')}>全部</button><button className={type === 'image' ? 'selected' : ''} onClick={() => changeFilter('image')}>图片</button><button className={type === 'audio' ? 'selected' : ''} onClick={() => changeFilter('audio')}>音频</button></div><span className="muted">共 {total} 个素材</span></div>
      {loading ? <div className="table-empty" role="status">正在加载素材…</div> : assets.length ? <div className="asset-grid">{assets.map(asset => <article className="asset-card" key={asset.id}><div className={`asset-thumb ${asset.type === 'audio' ? 'audio-thumb' : ''}`}>{asset.type === 'image' ? <img src={asset.url} alt={asset.name}/> : <><FileAudio size={34}/><audio controls preload="none" src={asset.url} aria-label={`播放音频：${asset.name}`}>当前浏览器不支持音频播放。</audio></>}</div><div className="asset-info"><strong title={asset.name}>{asset.name}</strong><span>{(asset.size / 1024 / 1024).toFixed(1)} MB · {dateLabel(asset.createdAt)}</span><code>ID {asset.id}</code></div><div className="asset-actions"><button onClick={() => navigator.clipboard.writeText(asset.id)} title="复制素材 ID">复制 ID</button>{can(user, 'assets:write') && <button onClick={() => remove(asset)} title="删除素材"><Trash2 size={16}/></button>}</div></article>)}</div> : <div className="empty-state"><ImageIcon size={36}/><h2>素材库还是空的</h2><p>上传图片或音频后，就可以在绘本编辑器中使用。</p></div>}
      <div className="pagination"><span>第 {page} 页</span><div><button disabled={page <= 1} onClick={() => { setLoading(true); setPage(page - 1) }}>上一页</button><button disabled={page * 24 >= total} onClick={() => { setLoading(true); setPage(page + 1) }}>下一页</button></div></div></section>
    <div className="upload-guidance"><UploadCloud size={18}/><span>图片支持 JPG、PNG、WebP（≤10 MB）；音频支持 MP3、AAC（≤20 MB）。</span></div>
  </>
}

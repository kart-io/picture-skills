import { useEffect, useState } from 'react'
import { Check, Plus, Tags, X } from 'lucide-react'
import { api } from './api'
import { can } from './navigation'
import type { AdminUser, Taxonomies, Taxonomy } from './types'
import { IconPicker } from './IconPicker'
import { ModalDialog } from './ModalDialog'

const kinds = [{ key: 'styles', label: '画风' }, { key: 'scenes', label: '场景' }, { key: 'characters', label: '角色分类' }, { key: 'ageGroups', label: '年龄组' }] as const
type Kind = typeof kinds[number]['key']
const empty = { code: '', nameZh: '', nameEn: '', icon: '', color: '#f3eee9', sortOrder: 0, enabled: true }

export function TaxonomiesPage({ user, onError }: { user: AdminUser; onError: (message: string) => void }) {
  const [data, setData] = useState<Taxonomies | null>(null)
  const [kind, setKind] = useState<Kind>('styles')
  const [editing, setEditing] = useState<Taxonomy | null>(null)
  const [form, setForm] = useState(empty)
  const [open, setOpen] = useState(false)
  const [busy, setBusy] = useState(false)
  const [statusBusy, setStatusBusy] = useState('')
  async function load() { const result = await api<Taxonomies>('/taxonomies'); setData(result.data) }
  useEffect(() => { void Promise.resolve().then(() => load().catch(err => onError(err.message))) }, [onError])
  function begin(item?: Taxonomy) {
    setEditing(item || null)
    setForm(item ? { code: item.code, nameZh: item.nameZh, nameEn: item.nameEn, icon: item.icon, color: item.color || '#f3eee9', sortOrder: item.sortOrder, enabled: item.enabled } : empty)
    setOpen(true)
  }
  async function save(event: React.FormEvent) {
    event.preventDefault(); setBusy(true)
    try {
      const pathKind = kind === 'ageGroups' ? 'age-groups' : kind
      if (editing) {
        const { code: _code, enabled: _enabled, ...body } = form; void _code; void _enabled
        await api(`/taxonomy?kind=${encodeURIComponent(pathKind)}&code=${encodeURIComponent(editing.code)}`, { method: 'PATCH', body })
      } else await api(`/taxonomy?kind=${encodeURIComponent(pathKind)}`, { method: 'POST', body: form })
      await load(); setOpen(false)
    } catch (err) { onError(err instanceof Error ? err.message : '保存失败') }
    finally { setBusy(false) }
  }
  async function toggleEnabled(item: Taxonomy) {
    const pathKind = kind === 'ageGroups' ? 'age-groups' : kind
    const nextEnabled = !item.enabled
    if (!nextEnabled && !window.confirm(`确定停用“${item.nameZh}”吗？停用后小程序不再提供该分类选项。`)) return
    const key = `${kind}:${item.code}`
    setStatusBusy(key)
    try {
      await api(`/taxonomy?kind=${encodeURIComponent(pathKind)}&code=${encodeURIComponent(item.code)}`, { method: 'PATCH', body: { enabled: nextEnabled } })
      await load()
    } catch (err) { onError(err instanceof Error ? err.message : '更新分类状态失败') }
    finally { setStatusBusy('') }
  }
  return <><div className="page-heading"><div><span className="eyebrow">ORGANIZE / 分类字典</span><h1>分类字典</h1><p>统一管理绘本的画风、场景与展示文案。</p></div>{can(user, 'stories:write') && <button className="button primary" onClick={() => begin()}><Plus size={18}/> 新增分类</button>}</div>
    <section className="surface list-surface"><div className="list-toolbar"><div className="segmented">{kinds.map(item => <button key={item.key} className={kind === item.key ? 'selected' : ''} onClick={() => setKind(item.key)}>{item.label}</button>)}</div><span className="muted">{data?.[kind]?.length || 0} 个分类</span></div><div className="table-wrap"><table><thead><tr><th>名称</th><th>Code</th><th>英文名</th><th>排序</th><th>状态</th><th>操作</th></tr></thead><tbody>{(data?.[kind] || []).map(item => { const key = `${kind}:${item.code}`; return <tr key={item.code}><td><div className="taxonomy-name"><span style={{ background: item.color || '#f3eee9' }}>{item.icon || <Tags size={16}/>}</span><strong>{item.nameZh}</strong></div></td><td><code>{item.code}</code></td><td>{item.nameEn || '—'}</td><td>{item.sortOrder}</td><td><span className={`status ${item.enabled ? 'status-published' : 'status-unpublished'}`}><i/>{item.enabled ? '启用' : '停用'}</span></td><td><div className="taxonomy-row-actions">{can(user, 'stories:write') && <><button className="text-button" onClick={() => begin(item)}>编辑</button><button className="text-button" disabled={statusBusy === key} onClick={() => void toggleEnabled(item)}>{statusBusy === key ? '处理中…' : item.enabled ? <><X size={14}/>停用</> : <><Check size={14}/>启用</>}</button></>}</div></td></tr> })}{data && data[kind].length === 0 && <tr><td colSpan={6}><div className="table-empty">暂无分类</div></td></tr>}</tbody></table></div></section>
    {open && <ModalDialog eyebrow="TAXONOMY" title={editing ? '编辑分类' : '新增分类'} onClose={() => setOpen(false)} closeDisabled={busy}>
      <form onSubmit={save} className="form-grid modal-form">
        <label>编码<input autoFocus={!editing} required disabled={!!editing} value={form.code} onChange={event => setForm({ ...form, code: event.target.value })} placeholder="watercolor"/></label>
        <label>中文名<input autoFocus={!!editing} required value={form.nameZh} onChange={event => setForm({ ...form, nameZh: event.target.value })}/></label>
        <label>英文名<input value={form.nameEn} onChange={event => setForm({ ...form, nameEn: event.target.value })}/></label>
        <div className="taxonomy-icon-field span-2"><IconPicker value={form.icon} onChange={icon => setForm(current => ({ ...current, icon }))} disabled={busy} title="分类" inline/></div>
        <label>颜色<input type="color" value={form.color} onChange={event => setForm({ ...form, color: event.target.value })}/></label>
        <label>排序<input type="number" value={form.sortOrder} onChange={event => setForm({ ...form, sortOrder: Number(event.target.value) })}/></label>
        <div className="modal-actions span-2"><button type="button" className="button ghost" disabled={busy} onClick={() => setOpen(false)}>取消</button><button className="button primary" disabled={busy}>{busy ? '保存中…' : '保存分类'}</button></div>
      </form>
    </ModalDialog>}
  </>
}

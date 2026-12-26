import { useEffect, useState } from 'react'
import { ArrowRight, ArrowUpFromLine, BookOpen, EyeOff, Plus, Search, SlidersHorizontal } from 'lucide-react'
import { api, query } from './api'
import { can, navigate } from './navigation'
import { Status } from './Status'
import { dateLabel } from './format'
import { ModalDialog } from './ModalDialog'
import { queryChanged } from './listQuery.mjs'
import type { AdminUser, Story } from './types'

export function Stories({ user, onError }: { user: AdminUser; onError: (message: string) => void }) {
  const [stories, setStories] = useState<Story[]>([])
  const [page, setPage] = useState(1)
  const [total, setTotal] = useState(0)
  const [search, setSearch] = useState('')
  const [keyword, setKeyword] = useState('')
  const [status, setStatus] = useState('')
  const [loading, setLoading] = useState(true)
  const [showCreate, setShowCreate] = useState(false)
  const [title, setTitle] = useState('')
  const [creating, setCreating] = useState(false)
  const [statusBusyId, setStatusBusyId] = useState('')
  const [version, setVersion] = useState(0)

  useEffect(() => {
    let active = true
    api<Story[]>(`/stories${query({ page, page_size: 20, q: keyword, status })}`).then(result => {
      if (!active) return
      setStories(result.data || []); setTotal(result.pagination?.total || 0)
    }).catch(err => { if (active) onError(err.message) }).finally(() => { if (active) setLoading(false) })
    return () => { active = false }
  }, [page, keyword, status, version, onError])

  async function togglePublish(event: React.MouseEvent, story: Story) {
    event.stopPropagation()
    const publish = story.status !== 'published'
    if (!publish && !window.confirm(`确定下架《${story.titleZh}》吗？下架后用户将无法在小程序中阅读。`)) return
    setStatusBusyId(story.id)
    try {
      await api(`/story/${publish ? 'publish' : 'unpublish'}?id=${encodeURIComponent(story.id)}`, {
        method: 'POST', body: publish ? {} : { reason: '从绘本列表下架' },
        ...(publish ? { revision: story.revision } : {}),
      })
      setLoading(true)
      setVersion(current => current + 1)
    } catch (err) { onError(err instanceof Error ? err.message : publish ? '发布失败' : '下架失败') }
    finally { setStatusBusyId('') }
  }

  async function create(event: React.FormEvent) {
    event.preventDefault()
    if (!title.trim()) return
    setCreating(true)
    try {
      const result = await api<Story>('/story', { method: 'POST', body: { titleZh: title.trim() } })
      setShowCreate(false); setTitle(''); navigate(`/story/${result.data.id}`)
    } catch (err) { onError(err instanceof Error ? err.message : '创建失败') }
    finally { setCreating(false) }
  }

  function searchStories(nextKeyword: string) {
    if (!queryChanged({ keyword, status, page }, { keyword: nextKeyword, status, page: 1 })) return
    setLoading(true)
    setPage(1)
    setKeyword(nextKeyword)
  }

  function filterStories(nextStatus: string) {
    if (!queryChanged({ keyword, status, page }, { keyword, status: nextStatus, page: 1 })) return
    setLoading(true)
    setPage(1)
    setStatus(nextStatus)
  }

  return <>
    <div className="page-heading"><div><span className="eyebrow">LIBRARY / 内容库</span><h1>绘本管理</h1><p>创建故事、逐页完善内容，再发布到小程序。</p></div>
      {can(user, 'stories:write') && <button className="button primary" onClick={() => setShowCreate(true)}><Plus size={18}/> 新建绘本</button>}
    </div>
    <div className="stat-strip"><div className="stat-tile"><div className="stat-tile-icon"><BookOpen size={23}/></div><div><span>当前筛选</span><strong>{total}</strong><small>本绘本</small></div></div><div className="stat-tip"><strong>从一个标题开始</strong><span>保存草稿后可上传封面和插图、编辑正文，再检查发布条件。</span><ArrowRight size={20}/></div></div>
    <section className="surface list-surface"><div className="list-toolbar"><form className="search-box" onSubmit={event => { event.preventDefault(); searchStories(search.trim()) }}><Search size={18}/><input aria-label="搜索绘本" placeholder="搜索中文或英文标题" value={search} onChange={event => setSearch(event.target.value)}/><button type="submit">搜索</button></form>
        <label className="filter-select"><SlidersHorizontal size={17}/><select aria-label="筛选状态" value={status} onChange={event => filterStories(event.target.value)}><option value="">全部状态</option><option value="draft">草稿</option><option value="published">已发布</option><option value="unpublished">已下架</option></select></label></div>
      <div className="table-wrap"><table><thead><tr><th>绘本</th><th>状态</th><th>正文页</th><th>收藏 / 读完</th><th>更新时间</th>{can(user, 'stories:publish') && <th>上下架</th>}<th></th></tr></thead><tbody>
        {stories.map(story => <tr key={story.id} onClick={() => navigate(`/story/${story.id}`)} onKeyDown={event => { if (event.target === event.currentTarget && (event.key === 'Enter' || event.key === ' ')) { event.preventDefault(); navigate(`/story/${story.id}`) } }} role="link" tabIndex={0} aria-label={`打开${story.titleZh}`} className="clickable-row"><td><div className="story-cell">{story.coverUrl ? <img src={story.coverUrl} alt=""/> : <div className="cover-placeholder"><BookOpen size={21}/></div>}<div><strong>{story.titleZh}</strong><span>{story.titleEn || `ID ${story.id}`}</span></div></div></td><td><Status value={story.status}/></td><td>{story.pageCount} 页</td><td>{story.favoriteCount || 0} / {story.completionCount || 0}</td><td>{dateLabel(story.updatedAt)}</td>{can(user, 'stories:publish') && <td><button type="button" className={`story-status-action ${story.status === 'published' ? 'is-published' : ''}`} disabled={statusBusyId === story.id || loading || story.status === 'archived'} onClick={event => { void togglePublish(event, story) }} aria-label={`${story.status === 'published' ? '下架' : '发布'}${story.titleZh}`}>{statusBusyId === story.id ? '处理中…' : story.status === 'published' ? <><EyeOff size={14}/>下架</> : <><ArrowUpFromLine size={14}/>发布</>}</button></td>}<td><button className="row-action" aria-label={`打开${story.titleZh}`}><ArrowRight size={18}/></button></td></tr>)}
        {!loading && stories.length === 0 && <tr><td colSpan={can(user, 'stories:publish') ? 7 : 6}><div className="table-empty"><BookOpen size={30}/><strong>还没有符合条件的绘本</strong><span>试试调整筛选，或创建第一本绘本。</span></div></td></tr>}
        {loading && <tr><td colSpan={can(user, 'stories:publish') ? 7 : 6}><div className="table-empty">正在加载绘本…</div></td></tr>}
      </tbody></table></div>
      <div className="pagination"><span>共 {total} 本 · 第 {page} 页</span><div><button disabled={page <= 1 || loading} onClick={() => { setLoading(true); setPage(page - 1) }}>上一页</button><button disabled={page * 20 >= total || loading} onClick={() => { setLoading(true); setPage(page + 1) }}>下一页</button></div></div>
    </section>
    {showCreate && <ModalDialog eyebrow="NEW STORY" title="新建绘本草稿" onClose={() => setShowCreate(false)} closeDisabled={creating}><form onSubmit={create} className="modal-form"><p>先输入中文标题，其他内容可以稍后补充。</p><label>中文标题<input autoFocus maxLength={200} value={title} onChange={event => setTitle(event.target.value)} placeholder="例如：池塘的秘密" required /></label><div className="modal-actions"><button type="button" className="button ghost" disabled={creating} onClick={() => setShowCreate(false)}>取消</button><button className="button primary" disabled={creating}>{creating ? '创建中…' : '创建草稿'}</button></div></form></ModalDialog>}
  </>
}

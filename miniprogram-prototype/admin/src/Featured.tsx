import { useEffect, useState } from 'react'
import { ArrowDown, ArrowUp, Plus, Sparkles, Trash2 } from 'lucide-react'
import { api, query } from './api'
import { can } from './navigation'
import type { AdminUser, FeaturedStory, Story } from './types'

async function allPublished(): Promise<Story[]> {
  const items: Story[] = []
  for (let page = 1; ; page++) {
    const result = await api<Story[]>(`/stories${query({ status: 'published', page, page_size: 100 })}`)
    items.push(...(result.data || []))
    if (items.length >= (result.pagination?.total || 0) || !(result.data || []).length) break
  }
  return items
}

export function Featured({ user, onError }: { user: AdminUser; onError: (message: string) => void }) {
  const [stories, setStories] = useState<Story[]>([])
  const [ids, setIds] = useState<string[]>([])
  const [initial, setInitial] = useState<string[]>([])
  const [selected, setSelected] = useState('')
  const [saving, setSaving] = useState(false)
  const [loading, setLoading] = useState(true)
  useEffect(() => {
    let active = true
    Promise.all([api<FeaturedStory[]>('/featured-stories'), allPublished()]).then(([featured, published]) => {
      if (!active) return
      const current = (featured.data || []).map(item => item.storyId)
      setIds(current); setInitial(current); setStories(published)
    }).catch(err => { if (active) onError(err.message) }).finally(() => { if (active) setLoading(false) })
    return () => { active = false }
  }, [onError])
  const byId = new Map(stories.map(story => [story.id, story]))
  const dirty = JSON.stringify(ids) !== JSON.stringify(initial)
  function move(index: number, offset: number) { setIds(current => { const next = [...current]; [next[index], next[index + offset]] = [next[index + offset], next[index]]; return next }) }
  async function save() {
    setSaving(true)
    try { await api('/featured-stories', { method: 'PUT', body: { storyIds: ids } }); setInitial([...ids]) }
    catch (err) { onError(err instanceof Error ? err.message : '保存失败') }
    finally { setSaving(false) }
  }
  return <><div className="page-heading"><div><span className="eyebrow">CURATION / 首页推荐</span><h1>首页推荐</h1><p>选择已发布绘本，并调整它们在首页轮播中的顺序。</p></div>{can(user, 'stories:publish') && <button className="button primary" onClick={save} disabled={!dirty || saving || loading}>{saving ? '保存中…' : '保存推荐位'}</button>}</div>
    <section className="surface featured-surface">
      <div className="featured-header"><div><span className="eyebrow">首页展示</span><h2>推荐顺序管理列表</h2><p>小程序将按此顺序展示；使用右侧箭头调整位置。</p></div><div className="featured-summary"><strong>{ids.length}</strong><span>本推荐绘本</span>{dirty && <em>有未保存修改</em>}</div></div>
      {loading ? <div className="featured-loading" role="status">正在加载推荐列表…</div> : <div className="featured-list">{ids.map((id, index) => {
        const story = byId.get(id)
        const title = story?.titleZh || `绘本 ${id}`
        return <article className="featured-item" key={id}>
          <div className="featured-rank"><small>位置</small><strong>{String(index + 1).padStart(2, '0')}</strong></div>
          {story?.coverUrl ? <img src={story.coverUrl} alt=""/> : <div className="featured-cover-placeholder"><Sparkles size={20}/></div>}
          <div className="featured-details"><strong>{title}</strong><span>{story?.titleEn || `绘本 ID ${id}`}</span></div>
          {can(user, 'stories:publish') && <div className="featured-controls" aria-label={`${title}排序与移除操作`}>
            <button type="button" title="上移" aria-label={`将${title}上移`} disabled={index === 0} onClick={() => move(index, -1)}><ArrowUp size={17}/></button>
            <button type="button" title="下移" aria-label={`将${title}下移`} disabled={index === ids.length - 1} onClick={() => move(index, 1)}><ArrowDown size={17}/></button>
            <button type="button" className="featured-remove" title="移除推荐" aria-label={`移除${title}`} onClick={() => setIds(current => current.filter(value => value !== id))}><Trash2 size={17}/></button>
          </div>}
        </article>
      })}{ids.length === 0 && <div className="featured-empty"><div><Sparkles size={24}/></div><h3>还没有推荐绘本</h3><p>从下方选择已发布绘本，添加到首页推荐。</p></div>}</div>}
      {can(user, 'stories:publish') && <div className="featured-add"><div className="featured-add-copy"><strong>添加推荐绘本</strong><span>只显示尚未加入列表的已发布绘本</span></div><select aria-label="选择要推荐的绘本" value={selected} disabled={loading || stories.every(story => ids.includes(story.id))} onChange={event => setSelected(event.target.value)}><option value="">{stories.length === 0 ? '暂无已发布绘本' : stories.every(story => ids.includes(story.id)) ? '已添加全部已发布绘本' : '选择已发布绘本…'}</option>{stories.filter(story => !ids.includes(story.id)).map(story => <option key={story.id} value={story.id}>{story.titleZh}</option>)}</select><button className="button ghost" disabled={!selected || loading} onClick={() => { setIds(current => [...current, selected]); setSelected('') }}><Plus size={17}/> 添加到列表</button></div>}</section>
  </>
}

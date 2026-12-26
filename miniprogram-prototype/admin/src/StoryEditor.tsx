import { useCallback, useEffect, useState } from 'react'
import { AlertCircle, ArrowDown, ArrowLeft, ArrowUp, BookOpen, CheckCircle2, Eye, ImagePlus, Plus, Save, Trash2, UploadCloud } from 'lucide-react'
import { api, ApiError } from './api'
import { can, navigate, registerNavigationGuard } from './navigation'
import { Status } from './Status'
import { ModalDialog } from './ModalDialog'
import type { AdminUser, Asset, PublishCheck, Story, StoryPage, Taxonomies } from './types'

type StoryForm = Pick<Story, 'titleZh' | 'titleEn' | 'coverAssetId' | 'summaryImageAssetId' | 'styleCode' | 'sceneCode' | 'ageMin' | 'ageMax' | 'theme' | 'summaryZh' | 'summaryEn' | 'coreValue'> & { tagsText: string; coverUrl: string; summaryImageUrl: string }
type PageForm = Pick<StoryPage, 'storyZh' | 'storyEn' | 'pinyin' | 'learningChar' | 'learningPinyin' | 'learningMeaning' | 'imagePrompt' | 'imageAssetId' | 'audioZhAssetId' | 'audioEnAssetId'> & { imageUrl: string; audioZhUrl: string; audioEnUrl: string }

function storyForm(story: Story): StoryForm { return {
  titleZh: story.titleZh || '', titleEn: story.titleEn || '', coverAssetId: story.coverAssetId, summaryImageAssetId: story.summaryImageAssetId,
  coverUrl: story.coverUrl || '', summaryImageUrl: story.summaryImageUrl || '', styleCode: story.styleCode || '', sceneCode: story.sceneCode || '',
  ageMin: story.ageMin || 0, ageMax: story.ageMax || 0, theme: story.theme || '', summaryZh: story.summaryZh || '', summaryEn: story.summaryEn || '',
  coreValue: story.coreValue || '', tagsText: (story.tags || []).join('、'),
} }
function pageForm(page: StoryPage): PageForm { return {
  storyZh: page.storyZh || '', storyEn: page.storyEn || '', pinyin: page.pinyin || '', learningChar: page.learningChar || '',
  learningPinyin: page.learningPinyin || '', learningMeaning: page.learningMeaning || '', imagePrompt: page.imagePrompt || '',
  imageAssetId: page.imageAssetId, imageUrl: page.imageUrl || '', audioZhAssetId: page.audioZhAssetId, audioZhUrl: page.audioZhUrl || '',
  audioEnAssetId: page.audioEnAssetId, audioEnUrl: page.audioEnUrl || '',
} }

async function upload(file: File, type: 'image' | 'audio') {
  const body = new FormData(); body.append('type', type); body.append('file', file)
  return (await api<Asset>('/asset', { method: 'POST', body })).data
}

function AssetUpload({ label, url, type = 'image', disabled, busy, onFile }: { label: string; url?: string; type?: 'image' | 'audio'; disabled: boolean; busy: boolean; onFile: (file: File) => void }) {
  return <div className={`upload-field ${url ? 'has-image' : ''}`}>
    {url && type === 'image' ? <img className="upload-preview" src={url} alt={label}/> : <div className="upload-placeholder">{type === 'image' ? <ImagePlus size={28}/> : <UploadCloud size={28}/>}<span>{url ? '已绑定音频' : label}</span></div>}
    {!disabled && <label className="upload-overlay"><UploadCloud size={16}/>{busy ? '上传中…' : url ? '替换素材' : '上传素材'}<input type="file" accept={type === 'image' ? 'image/png,image/jpeg,image/webp' : 'audio/mpeg,audio/aac'} disabled={busy} onChange={event => { const file = event.target.files?.[0]; if (file) onFile(file); event.target.value = '' }}/></label>}
  </div>
}

export function StoryEditor({ id, user, onError }: { id: string; user: AdminUser; onError: (message: string) => void }) {
  const [story, setStory] = useState<Story | null>(null)
  const [form, setForm] = useState<StoryForm | null>(null)
  const [pageDraft, setPageDraft] = useState<PageForm | null>(null)
  const [pageIndex, setPageIndex] = useState(0)
  const [tab, setTab] = useState<'details' | 'pages' | 'check'>('details')
  const [taxonomies, setTaxonomies] = useState<Taxonomies | null>(null)
  const [check, setCheck] = useState<PublishCheck | null>(null)
  const [busy, setBusy] = useState('')
  const [notice, setNotice] = useState('')
  const [dirty, setDirty] = useState(false)
  const [pageDirty, setPageDirty] = useState(false)
  const [preview, setPreview] = useState(false)
  const editable = !!story && story.status !== 'published' && can(user, 'stories:write')
  const pages = story?.pages || []
  const currentPage = pages[pageIndex]

  const load = useCallback(async (selected = 0) => {
    const result = await api<Story>(`/story?id=${encodeURIComponent(id)}`)
    setStory(result.data); setForm(storyForm(result.data)); setCheck(result.data.publishCheck || null)
    const next = Math.min(selected, Math.max(0, (result.data.pages || []).length - 1))
    setPageIndex(next); setPageDraft(result.data.pages?.[next] ? pageForm(result.data.pages[next]) : null)
    setDirty(false); setPageDirty(false)
  }, [id])

  useEffect(() => {
    void Promise.resolve().then(() => load().catch(err => onError(err.message)))
    api<Taxonomies>('/taxonomies').then(result => setTaxonomies(result.data)).catch(() => {})
  }, [load, onError])

  useEffect(() => {
    if (!dirty && !pageDirty) return
    const warn = (event: BeforeUnloadEvent) => { event.preventDefault() }
    window.addEventListener('beforeunload', warn)
    return () => window.removeEventListener('beforeunload', warn)
  }, [dirty, pageDirty])

  useEffect(() => {
    if (!dirty && !pageDirty) return
    return registerNavigationGuard(() => window.confirm('有尚未保存的修改，确定离开吗？'))
  }, [dirty, pageDirty])

  function errorMessage(err: unknown) {
    if (err instanceof ApiError && err.code === 'StoryRevisionConflict') return '绘本已被其他人修改。请刷新内容，再重新编辑。'
    return err instanceof Error ? err.message : '操作失败'
  }
  async function run(name: string, action: () => Promise<void>) {
    setBusy(name); setNotice('')
    try { await action() } catch (err) { onError(errorMessage(err)) }
    finally { setBusy('') }
  }
  function updateForm<K extends keyof StoryForm>(key: K, value: StoryForm[K]) { setForm(old => old ? { ...old, [key]: value } : old); setDirty(true) }
  function updatePage<K extends keyof PageForm>(key: K, value: PageForm[K]) { setPageDraft(old => old ? { ...old, [key]: value } : old); setPageDirty(true) }
  function selectPage(index: number) {
    if (pageDirty && !window.confirm('当前页面尚未保存，确定切换吗？')) return
    setPageIndex(index); setPageDraft(pageForm(pages[index])); setPageDirty(false)
  }
  async function saveDetails() {
    if (!story || !form) return
    if (pageDirty) { onError('请先保存正文页的修改'); return }
    if (!form.titleZh.trim()) { onError('请填写中文标题'); return }
    await run('save-details', async () => {
      const { tagsText, coverUrl: _coverUrl, summaryImageUrl: _summaryImageUrl, ...values } = form
      void _coverUrl; void _summaryImageUrl
      await api<Story>(`/story?id=${encodeURIComponent(id)}`, { method: 'PATCH', revision: story.revision, body: { ...values, tags: tagsText.split(/[、,，]/).map(value => value.trim()).filter(Boolean) } })
      await load(pageIndex); setNotice('绘本信息已保存')
    })
  }
  async function savePage() {
    if (!story || !currentPage || !pageDraft) return
    if (dirty) { onError('请先保存绘本信息的修改'); return }
    await run('save-page', async () => {
      const { imageUrl: _imageUrl, audioZhUrl: _audioZhUrl, audioEnUrl: _audioEnUrl, ...values } = pageDraft
      void _imageUrl; void _audioZhUrl; void _audioEnUrl
      await api<StoryPage>(`/story/page?story_id=${encodeURIComponent(id)}&page_id=${encodeURIComponent(currentPage.id)}`, { method: 'PATCH', revision: story.revision, body: values })
      await load(pageIndex); setNotice(`第 ${pageIndex + 1} 页已保存`)
    })
  }
  async function addPage() {
    if (!story) return
    if (dirty || pageDirty) { onError('请先保存当前修改，再添加页面'); return }
    await run('add-page', async () => {
      await api<StoryPage>(`/story/page?story_id=${encodeURIComponent(id)}`, { method: 'POST', revision: story.revision, body: {} })
      await load(pages.length); setTab('pages'); setNotice('已新增正文页')
    })
  }
  async function removePage() {
    if (!story || !currentPage || !window.confirm(`确定删除第 ${pageIndex + 1} 页吗？此操作无法撤销。`)) return
    await run('remove-page', async () => { await api<void>(`/story/page?story_id=${encodeURIComponent(id)}&page_id=${encodeURIComponent(currentPage.id)}`, { method: 'DELETE', revision: story.revision }); await load(pageIndex); setNotice('页面已删除') })
  }
  async function movePage(direction: -1 | 1) {
    if (!story || pageIndex + direction < 0 || pageIndex + direction >= pages.length) return
    if (pageDirty || dirty) { onError('请先保存当前修改，再调整顺序'); return }
    await run('move-page', async () => {
      const ids = pages.map(page => page.id); [ids[pageIndex], ids[pageIndex + direction]] = [ids[pageIndex + direction], ids[pageIndex]]
      await api(`/story/pages/order?story_id=${encodeURIComponent(id)}`, { method: 'PUT', revision: story.revision, body: { pageIds: ids } })
      await load(pageIndex + direction); setNotice('页面顺序已更新')
    })
  }
  async function validate() {
    await run('validate', async () => { const result = await api<PublishCheck>(`/story/validate?id=${encodeURIComponent(id)}`, { method: 'POST', body: {} }); setCheck(result.data); setTab('check') })
  }
  async function deleteStory() {
    if (!story || !window.confirm(`确定删除《${story.titleZh}》吗？删除后无法恢复。`)) return
    await run('delete', async () => { await api<void>(`/story?id=${encodeURIComponent(id)}`, { method: 'DELETE' }); navigate('/stories', true) })
  }
  async function uploadStoryAsset(file: File, kind: 'cover' | 'summary') {
    await run(`upload-${kind}`, async () => {
      const asset = await upload(file, 'image')
      if (kind === 'cover') { updateForm('coverAssetId', asset.id); updateForm('coverUrl', asset.url) }
      else { updateForm('summaryImageAssetId', asset.id); updateForm('summaryImageUrl', asset.url) }
      setNotice('素材已上传，请点击“保存信息”完成绑定')
    })
  }
  async function uploadPageAsset(file: File, kind: 'image' | 'audioZh' | 'audioEn') {
    await run(`upload-${kind}`, async () => {
      const asset = await upload(file, kind === 'image' ? 'image' : 'audio')
      if (kind === 'image') { updatePage('imageAssetId', asset.id); updatePage('imageUrl', asset.url) }
      if (kind === 'audioZh') { updatePage('audioZhAssetId', asset.id); updatePage('audioZhUrl', asset.url) }
      if (kind === 'audioEn') { updatePage('audioEnAssetId', asset.id); updatePage('audioEnUrl', asset.url) }
      setNotice('素材已上传，请点击“保存本页”完成绑定')
    })
  }

  if (!story || !form) return <div className="screen-loading">正在加载绘本…</div>
  return <div className="editor">
    <button className="back-link" onClick={() => navigate('/stories')}><ArrowLeft size={17}/> 返回绘本列表</button>
    <div className="page-heading editor-heading"><div><div className="editor-title-line"><h1>{story.titleZh}</h1><Status value={story.status}/></div><p>绘本 ID {story.id} · 版本 {story.revision} · {story.pageCount} 页正文</p></div><div className="editor-actions"><button className="button ghost" onClick={() => setPreview(true)}><Eye size={17}/> 预览</button></div></div>
    {notice && <div className="success-box" role="status"><CheckCircle2 size={18}/>{notice}</div>}
    {story.status === 'published' && <div className="info-box"><AlertCircle size={18}/>已发布绘本需先下架，才能修改内容。</div>}
    <div className="editor-tabs" role="tablist"><button className={tab === 'details' ? 'selected' : ''} onClick={() => setTab('details')}>基本信息</button><button className={tab === 'pages' ? 'selected' : ''} onClick={() => setTab('pages')}>正文页面 <span>{pages.length}</span></button><button className={tab === 'check' ? 'selected' : ''} onClick={() => setTab('check')}>发布检查</button></div>
    {tab === 'details' && <div className="editor-grid"><section className="surface form-surface"><div className="section-heading"><div><h2>故事信息</h2><p>标题、分类与读者可见的简介</p></div></div><div className="form-grid"><label className="span-2">中文标题 <b>*</b><input disabled={!editable} maxLength={200} value={form.titleZh} onChange={event => updateForm('titleZh', event.target.value)}/></label><label className="span-2">英文标题<input disabled={!editable} maxLength={200} value={form.titleEn} onChange={event => updateForm('titleEn', event.target.value)}/></label><label>画风<select disabled={!editable} value={form.styleCode} onChange={event => updateForm('styleCode', event.target.value)}><option value="">请选择画风</option>{taxonomies?.styles.filter(item => item.enabled || item.code === form.styleCode).map(item => <option key={item.code} value={item.code}>{item.nameZh}</option>)}</select></label><label>场景<select disabled={!editable} value={form.sceneCode} onChange={event => updateForm('sceneCode', event.target.value)}><option value="">请选择场景</option>{taxonomies?.scenes.filter(item => item.enabled || item.code === form.sceneCode).map(item => <option key={item.code} value={item.code}>{item.nameZh}</option>)}</select></label><label>最小年龄<input disabled={!editable} type="number" min="0" max="18" value={form.ageMin} onChange={event => updateForm('ageMin', Number(event.target.value))}/></label><label>最大年龄<input disabled={!editable} type="number" min="0" max="18" value={form.ageMax} onChange={event => updateForm('ageMax', Number(event.target.value))}/></label><label className="span-2">主题<input disabled={!editable} value={form.theme} onChange={event => updateForm('theme', event.target.value)} placeholder="如：自然、友谊"/></label><label className="span-2">标签<span className="field-hint">用顿号或逗号分隔</span><input disabled={!editable} value={form.tagsText} onChange={event => updateForm('tagsText', event.target.value)} placeholder="成长、探索、友谊"/></label><label className="span-2">中文总结<textarea disabled={!editable} rows={4} value={form.summaryZh} onChange={event => updateForm('summaryZh', event.target.value)} placeholder="故事结束后展示给小读者的内容"/></label><label className="span-2">英文总结<textarea disabled={!editable} rows={3} value={form.summaryEn} onChange={event => updateForm('summaryEn', event.target.value)}/></label><label className="span-2">核心价值<input disabled={!editable} value={form.coreValue} onChange={event => updateForm('coreValue', event.target.value)} placeholder="这本绘本想传递什么？"/></label></div>{editable && <div className="form-footer"><span>{dirty ? '有未保存的修改' : '所有修改已保存'}</span><button className="button primary" disabled={!dirty || !!busy} onClick={saveDetails}><Save size={17}/>{busy === 'save-details' ? '保存中…' : '保存信息'}</button></div>}</section>
      <aside className="media-column"><section className="surface media-card"><h3>绘本封面 <b>*</b></h3><p>显示在首页和列表中</p><AssetUpload label="上传封面图片" url={form.coverUrl} disabled={!editable} busy={!!busy} onFile={file => uploadStoryAsset(file, 'cover')}/><small>支持 JPG、PNG、WebP，最大 10 MB</small></section><section className="surface media-card"><h3>总结页插图</h3><p>显示在故事结尾</p><AssetUpload label="上传总结页图片" url={form.summaryImageUrl} disabled={!editable} busy={!!busy} onFile={file => uploadStoryAsset(file, 'summary')}/></section></aside></div>}
    {tab === 'pages' && <div className="pages-layout"><aside className="surface page-list"><div className="section-heading"><h2>正文页面</h2>{editable && <button className="icon-button" title="新增页面" onClick={addPage} disabled={!!busy}><Plus size={19}/></button>}</div><div className="page-items">{pages.map((page, index) => <button key={page.id} className={`page-item ${pageIndex === index ? 'selected' : ''}`} onClick={() => selectPage(index)}><span className="page-number">{String(index + 1).padStart(2, '0')}</span><span><strong>第 {index + 1} 页</strong><small>{page.storyZh || '待填写正文'}</small></span>{page.imageAssetId ? <CheckCircle2 size={16}/> : <AlertCircle size={16}/>}</button>)}</div>{editable && <button className="add-page" onClick={addPage} disabled={!!busy}><Plus size={17}/> 添加正文页</button>}</aside>
      <section className="surface page-editor">{currentPage && pageDraft ? <><div className="section-heading"><div><span className="eyebrow">PAGE {String(pageIndex + 1).padStart(2, '0')}</span><h2>第 {pageIndex + 1} 页</h2><p>编辑正文、插图和跟读素材</p></div>{editable && <div className="page-controls"><button className="icon-button" title="上移" disabled={pageIndex === 0 || !!busy} onClick={() => movePage(-1)}><ArrowUp size={17}/></button><button className="icon-button" title="下移" disabled={pageIndex === pages.length - 1 || !!busy} onClick={() => movePage(1)}><ArrowDown size={17}/></button><button className="icon-button danger" title="删除本页" disabled={!!busy} onClick={removePage}><Trash2 size={17}/></button></div>}</div>
        <div className="page-editor-grid"><div className="form-grid"><label className="span-2">中文正文 <b>*</b><textarea disabled={!editable} rows={5} value={pageDraft.storyZh} onChange={event => updatePage('storyZh', event.target.value)} placeholder="在这里写下这一页的故事…"/></label><label className="span-2">英文正文<textarea disabled={!editable} rows={4} value={pageDraft.storyEn} onChange={event => updatePage('storyEn', event.target.value)}/></label><label className="span-2">拼音<textarea disabled={!editable} rows={2} value={pageDraft.pinyin} onChange={event => updatePage('pinyin', event.target.value)}/></label><label>学习汉字<input disabled={!editable} value={pageDraft.learningChar} onChange={event => updatePage('learningChar', event.target.value)}/></label><label>汉字拼音<input disabled={!editable} value={pageDraft.learningPinyin} onChange={event => updatePage('learningPinyin', event.target.value)}/></label><label className="span-2">汉字释义<input disabled={!editable} value={pageDraft.learningMeaning} onChange={event => updatePage('learningMeaning', event.target.value)}/></label><label className="span-2">画面提示<input disabled={!editable} value={pageDraft.imagePrompt} onChange={event => updatePage('imagePrompt', event.target.value)} placeholder="供插画制作参考"/></label></div><div className="page-media"><h3>本页插图 <b>*</b></h3><AssetUpload label="上传页面插图" url={pageDraft.imageUrl} disabled={!editable} busy={!!busy} onFile={file => uploadPageAsset(file, 'image')}/><h3>朗读音频</h3><div className="audio-upload-row"><AssetUpload label="中文音频" type="audio" url={pageDraft.audioZhUrl} disabled={!editable} busy={!!busy} onFile={file => uploadPageAsset(file, 'audioZh')}/><AssetUpload label="英文音频" type="audio" url={pageDraft.audioEnUrl} disabled={!editable} busy={!!busy} onFile={file => uploadPageAsset(file, 'audioEn')}/></div></div></div>
        {editable && <div className="form-footer"><span>{pageDirty ? '本页有未保存的修改' : '本页已保存'}</span><button className="button primary" disabled={!pageDirty || !!busy} onClick={savePage}><Save size={17}/>{busy === 'save-page' ? '保存中…' : '保存本页'}</button></div>}</> : <div className="empty-state"><BookOpen size={32}/><h2>还没有正文页</h2><p>添加第一页，开始创作故事。</p>{editable && <button className="button primary" onClick={addPage}><Plus size={17}/> 添加正文页</button>}</div>}</section></div>}
    {tab === 'check' && <section className="surface check-surface"><div className="section-heading"><div><h2>发布检查</h2><p>服务端会检查必填内容与素材绑定情况；状态请在绘本列表操作。</p></div><button className="button ghost" onClick={validate} disabled={!!busy}>重新检查</button></div>{check && <><div className={`check-summary ${check.canPublish ? 'ready' : 'blocked'}`}>{check.canPublish ? <CheckCircle2 size={28}/> : <AlertCircle size={28}/>}<div><strong>{check.canPublish ? '内容已满足发布条件' : `还有 ${check.errors.length} 项需要补充`}</strong><span>{check.canPublish ? '可返回绘本列表发布。' : '请根据下方提示完善内容后再次检查。'}</span></div></div>{check.errors.length > 0 && <div className="issues"><h3>必须修正</h3>{check.errors.map((issue, index) => <div className="issue" key={index}><AlertCircle size={16}/><span>{issue.message}</span><code>{issue.field}</code></div>)}</div>}{check.warnings.length > 0 && <div className="issues warnings"><h3>建议补充</h3>{check.warnings.map((issue, index) => <div className="issue" key={index}><AlertCircle size={16}/><span>{issue.message}</span><code>{issue.field}</code></div>)}</div>}</>}</section>}
    {can(user, 'stories:delete') && story.status !== 'published' && <div className="danger-zone"><button onClick={deleteStory} disabled={!!busy}><Trash2 size={16}/> 删除这本绘本</button></div>}
    {preview && <ModalDialog eyebrow="STORY PREVIEW" title={story.titleZh} onClose={() => setPreview(false)} className="preview-dialog"><div className="preview-pages">{pages.map(page => <div className="preview-page" key={page.id}>{page.imageUrl ? <img src={page.imageUrl} alt=""/> : <div className="preview-placeholder">插图待补充</div>}<div><span>第 {page.pageNum} 页</span><p>{page.storyZh || '正文待补充'}</p><small>{page.storyEn}</small></div></div>)}<div className="preview-page summary-preview"><div><span>故事总结</span><p>{story.summaryZh || '总结待补充'}</p><small>{story.summaryEn}</small></div></div></div></ModalDialog>}
  </div>
}

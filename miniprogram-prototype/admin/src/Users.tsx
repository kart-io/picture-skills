import { useEffect, useState } from 'react'
import { ArrowLeft, ArrowRight, BookOpen, Heart, Search, Trash2, UsersRound } from 'lucide-react'
import { api, query } from './api'
import { dateLabel } from './format'
import { can, navigate } from './navigation'
import { ModalDialog } from './ModalDialog'
import { queryChanged } from './listQuery.mjs'
import type { AdminUser, MiniUser, MiniUserDetail, UserFavorite, UserReading } from './types'
import './Users.css'

const pageSize = 20
function name(user: MiniUser) { return user.nickname?.trim() || `用户 ${user.id}` }
function storyStatus(status: string) { return ({ published: '已发布', draft: '草稿', unpublished: '已下架', archived: '已归档' } as Record<string, string>)[status] || '已删除' }
function Avatar({ user }: { user: MiniUser }) { return user.avatarUrl ? <img className="mini-user-avatar" src={user.avatarUrl} alt=""/> : <span className="mini-user-avatar mini-user-initial">{name(user).slice(0, 1)}</span> }

interface RawUserDTO {
  user_id: string
  username?: string
  nickname?: string
  avatar?: string
  last_login_at?: number
}

function mapUserDTO(raw: RawUserDTO): MiniUser {
  return {
    id: raw.user_id,
    nickname: raw.nickname || raw.username || '',
    avatarUrl: raw.avatar || '',
    age: 0,
    createdAt: '',
    lastLoginAt: raw.last_login_at ? new Date(raw.last_login_at * 1000).toISOString() : null,
  }
}

export function Users({ onError }: { onError: (message: string) => void }) {
  const [rows, setRows] = useState<MiniUser[]>([])
  const [search, setSearch] = useState('')
  const [keyword, setKeyword] = useState('')
  const [page, setPage] = useState(1)
  const [total, setTotal] = useState(0)
  const [loading, setLoading] = useState(true)
  function searchUsers(nextKeyword: string) {
    if (!queryChanged({ keyword, page }, { keyword: nextKeyword, page: 1 })) return
    setLoading(true)
    setPage(1)
    setKeyword(nextKeyword)
  }
  useEffect(() => {
    let active = true
    api<RawUserDTO[]>(`/users${query({ keyword, page, page_size: pageSize })}`).then(result => {
      if (active) { setRows((result.data || []).map(mapUserDTO)); setTotal(result.pagination?.total || 0) }
    }).catch(error => { if (active) onError(error.message) }).finally(() => { if (active) setLoading(false) })
    return () => { active = false }
  }, [keyword, page, onError])
  return <>
    <div className="page-heading"><div><span className="eyebrow">AUDIENCE / 用户</span><h1>用户管理</h1><p>查看已授权用户的资料、阅读与收藏记录。</p></div></div>
    <div className="stat-strip"><div className="stat-tile"><div className="stat-tile-icon"><UsersRound size={23}/></div><div><span>当前筛选</span><strong>{total}</strong><small>位用户</small></div></div></div>
    <section className="surface list-surface"><div className="list-toolbar"><form className="search-box" onSubmit={event => { event.preventDefault(); searchUsers(search.trim()) }}><Search size={18}/><input aria-label="搜索用户" placeholder="搜索昵称或输入用户 ID" value={search} onChange={event => setSearch(event.target.value)}/><button>搜索</button></form></div>
      <div className="table-wrap"><table><thead><tr><th>用户</th><th>用户 ID</th><th>年龄</th><th>注册时间</th><th>最近登录</th><th></th></tr></thead><tbody>
        {!loading && rows.map(row => <tr key={row.id} className="clickable-row" role="link" tabIndex={0} aria-label={`查看${name(row)}`} onClick={() => navigate(`/user/${row.id}`)} onKeyDown={event => { if (event.target === event.currentTarget && (event.key === 'Enter' || event.key === ' ')) { event.preventDefault(); navigate(`/user/${row.id}`) } }}><td><div className="mini-user-cell"><Avatar user={row}/><strong>{name(row)}</strong></div></td><td>{row.id}</td><td>{row.age > 0 ? `${row.age} 岁` : '—'}</td><td>{dateLabel(row.createdAt)}</td><td>{dateLabel(row.lastLoginAt)}</td><td><button className="row-action" aria-label={`查看${name(row)}`}><ArrowRight size={18}/></button></td></tr>)}
        {loading && <tr><td colSpan={6}><div className="table-empty">正在加载用户…</div></td></tr>}
        {!loading && rows.length === 0 && <tr><td colSpan={6}><div className="table-empty"><UsersRound size={30}/><strong>没有符合条件的用户</strong><span>试试昵称或用户 ID。</span></div></td></tr>}
      </tbody></table></div>
      <div className="pagination"><span>共 {total} 位 · 第 {page} 页</span><div><button disabled={page <= 1 || loading} onClick={() => { setLoading(true); setPage(page - 1) }}>上一页</button><button disabled={page * pageSize >= total || loading} onClick={() => { setLoading(true); setPage(page + 1) }}>下一页</button></div></div>
    </section>
  </>
}

export function UserDetail({ id, user, onError }: { id: string; user: AdminUser; onError: (message: string) => void }) {
  const [detail, setDetail] = useState<MiniUserDetail | null>(null)
  const [tab, setTab] = useState<'reading' | 'favorites'>('reading')
  const [page, setPage] = useState(1)
  const [total, setTotal] = useState(0)
  const [readings, setReadings] = useState<UserReading[]>([])
  const [favorites, setFavorites] = useState<UserFavorite[]>([])
  const [loading, setLoading] = useState(true)
  const [confirmOpen, setConfirmOpen] = useState(false)
  const [confirmation, setConfirmation] = useState('')
  const [deleting, setDeleting] = useState(false)
  function changeTab(nextTab: 'reading' | 'favorites') {
    if (!queryChanged({ tab, page }, { tab: nextTab, page: 1 })) return
    setLoading(true)
    setTab(nextTab)
    setPage(1)
  }
  useEffect(() => {
    let active = true
    api<MiniUserDetail>(`/user/engagement?user_id=${encodeURIComponent(id)}`).then(result => { if (active) setDetail(result.data) }).catch(error => { if (active) onError(error.message) })
    return () => { active = false }
  }, [id, onError])
  useEffect(() => {
    let active = true
    if (tab === 'reading') api<UserReading[]>(`/user/reading-history${query({ user_id: id, page, page_size: pageSize })}`).then(result => {
      if (active) { setReadings(result.data || []); setTotal(result.pagination?.total || 0) }
    }).catch(error => { if (active) onError(error.message) }).finally(() => { if (active) setLoading(false) })
    else api<UserFavorite[]>(`/user/favorites${query({ user_id: id, page, page_size: pageSize })}`).then(result => {
      if (active) { setFavorites(result.data || []); setTotal(result.pagination?.total || 0) }
    }).catch(error => { if (active) onError(error.message) }).finally(() => { if (active) setLoading(false) })
    return () => { active = false }
  }, [id, tab, page, onError])
  async function remove() {
    if (confirmation !== id) return
    setDeleting(true)
    try { await api<void>(`/user?user_id=${encodeURIComponent(id)}`, { method: 'DELETE' }); navigate('/users') }
    catch (error) { onError(error instanceof Error ? error.message : '删除失败'); setConfirmOpen(false) }
    finally { setDeleting(false) }
  }
  return <>
    <button className="back-link" onClick={() => navigate('/users')}><ArrowLeft size={16}/>返回用户列表</button>
    <div className="page-heading user-detail-heading"><div><span className="eyebrow">USER / {id}</span><h1>{detail ? name(detail.user) : '用户详情'}</h1><p>用户 ID {id} · 注册于 {dateLabel(detail?.user.createdAt)}</p></div>{can(user, 'users:delete') && detail && <button className="button user-delete-button" onClick={() => { setConfirmation(''); setConfirmOpen(true) }}><Trash2 size={17}/>删除用户</button>}</div>
    {detail && <><section className="surface user-profile"><Avatar user={detail.user}/><div><strong>{name(detail.user)}</strong><span>年龄：{detail.user.age > 0 ? `${detail.user.age} 岁` : '未填写'}　最近登录：{dateLabel(detail.user.lastLoginAt)}</span></div></section>
      <div className="user-stats"><div className="surface"><span>阅读绘本</span><strong>{detail.readingCount}</strong></div><div className="surface"><span>已读完</span><strong>{detail.completedCount}</strong></div><div className="surface"><span>收藏</span><strong>{detail.favoriteCount}</strong></div><div className="surface"><span>已学汉字</span><strong>{detail.learnedCharacters}</strong></div></div></>}
    <section className="surface list-surface"><div className="user-tabs"><button className={tab === 'reading' ? 'active' : ''} onClick={() => changeTab('reading')}><BookOpen size={17}/>阅读历史</button><button className={tab === 'favorites' ? 'active' : ''} onClick={() => changeTab('favorites')}><Heart size={17}/>收藏绘本</button></div>
      <div className="table-wrap"><table>{tab === 'reading' ? <><thead><tr><th>绘本</th><th>进度</th><th>阅读次数</th><th>读完</th><th>最近阅读</th></tr></thead><tbody>{!loading && readings.map(row => <tr key={row.storyId}><td>{row.titleZh || `绘本 ${row.storyId}`}</td><td>第 {row.lastPage} 页</td><td>{row.readCount}</td><td>{row.completedAt ? dateLabel(row.completedAt) : '未读完'}</td><td>{dateLabel(row.lastReadAt)}</td></tr>)}{!loading && readings.length === 0 && <tr><td colSpan={5}><div className="table-empty">暂无阅读记录</div></td></tr>}{loading && <tr><td colSpan={5}><div className="table-empty">正在加载…</div></td></tr>}</tbody></> : <><thead><tr><th>绘本</th><th>状态</th><th>收藏时间</th></tr></thead><tbody>{!loading && favorites.map(row => <tr key={row.storyId}><td><div className="mini-user-cell">{row.coverUrl ? <img className="favorite-cover" src={row.coverUrl} alt=""/> : <span className="favorite-cover favorite-cover-empty"><BookOpen size={18}/></span>}<strong>{row.titleZh || `绘本 ${row.storyId}`}</strong></div></td><td>{storyStatus(row.status)}</td><td>{dateLabel(row.createdAt)}</td></tr>)}{!loading && favorites.length === 0 && <tr><td colSpan={3}><div className="table-empty">暂无收藏记录</div></td></tr>}{loading && <tr><td colSpan={3}><div className="table-empty">正在加载…</div></td></tr>}</tbody></>}</table></div>
      <div className="pagination"><span>共 {total} 条 · 第 {page} 页</span><div><button disabled={page <= 1 || loading} onClick={() => { setLoading(true); setPage(page - 1) }}>上一页</button><button disabled={page * pageSize >= total || loading} onClick={() => { setLoading(true); setPage(page + 1) }}>下一页</button></div></div>
    </section>
    {confirmOpen && <ModalDialog eyebrow="DELETE USER" title="删除用户" onClose={() => setConfirmOpen(false)} closeDisabled={deleting}><p>此操作会删除用户资料、阅读、收藏和学习记录，并回退绘本计数。旧的小程序登录令牌将失效；再次授权会创建新的空白账号。</p><label className="user-confirm-label">输入用户 ID {id} 确认<input autoFocus value={confirmation} onChange={event => setConfirmation(event.target.value)} /></label><div className="modal-actions"><button type="button" className="button ghost" disabled={deleting} onClick={() => setConfirmOpen(false)}>取消</button><button type="button" className="button user-delete-button" disabled={confirmation !== id || deleting} onClick={remove}>{deleting ? '删除中…' : '确认删除'}</button></div></ModalDialog>}
  </>
}

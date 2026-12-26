import { useEffect, useState } from 'react'
import { BookOpen, ChevronDown, ChevronRight, FolderOpen, Images, LayoutDashboard, LogOut, Menu, Settings2, Sparkles, Tags, UsersRound, X } from 'lucide-react'
import { ApiError, authApi, readSession, saveSession } from './api'
import { can, confirmNavigation, consumeNavigationApproval, navigate } from './navigation'
import type { Session } from './types'
import { Stories } from './Stories'
import { StoryEditor } from './StoryEditor'
import { Assets } from './Assets'
import { TaxonomiesPage } from './Taxonomies'
import { Featured } from './Featured'
import { Users, UserDetail } from './Users'
import { AppConfig } from './AppConfig'
import { appConfigMenu, findAppConfigSection } from './appConfigMenu'
import './App.css'

type View = { name: string; id?: string }

function route(): View {
  const parts = window.location.hash.replace(/^#\/?/, '').split('/')
  return { name: parts[0] || 'stories', id: parts[1] }
}

function Login({ onLogin }: { onLogin: (session: Session) => void }) {
  const [account, setAccount] = useState('')
  const [password, setPassword] = useState('')
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  async function submit(event: React.FormEvent) {
    event.preventDefault()
    setBusy(true); setError('')
    try { onLogin(await authApi.login(account.trim(), password)) }
    catch (err) { setError(err instanceof Error ? err.message : '登录失败') }
    finally { setBusy(false) }
  }
  return <div className="login-page">
    <div className="login-art" aria-hidden="true"><div className="login-orbit"><BookOpen size={96} strokeWidth={1.2} /></div><p>把每一个故事<br />带到孩子面前。</p></div>
    <div className="login-panel"><div className="brand brand-login"><span className="brand-mark"><BookOpen size={22}/></span><span>绘本工作台</span></div>
      <div className="login-form-wrap"><span className="eyebrow">CONTENT STUDIO</span><h1>欢迎回来</h1><p className="muted">登录后管理绘本内容与发布流程</p>
        <form onSubmit={submit} className="login-form"><label>账号<input autoComplete="username" type="email" value={account} onChange={e => setAccount(e.target.value)} placeholder="name@example.com" required /></label>
          <label>密码<input autoComplete="current-password" type="password" value={password} onChange={e => setPassword(e.target.value)} placeholder="输入管理账号密码" required /></label>
          {error && <div className="error-box" role="alert">{error}</div>}
          <button className="button primary full" disabled={busy}>{busy ? '登录中…' : '登录工作台'} <ChevronRight size={18}/></button></form>
        <p className="login-hint">使用后端配置的运营人员账号登录。</p></div>
    </div>
  </div>
}

const menu = [
  { path: 'stories', label: '绘本管理', icon: BookOpen, permission: 'stories:read' },
  { path: 'assets', label: '素材库', icon: Images, permission: 'assets:read' },
  { path: 'taxonomies', label: '分类字典', icon: Tags, permission: 'stories:read' },
  { path: 'featured', label: '首页推荐', icon: Sparkles, permission: 'stories:read' },
  { path: 'users', label: '用户管理', icon: UsersRound, permission: 'users:read' },
  { path: 'app-config', label: '小程序配置', icon: Settings2, permission: 'app-config:read' },
]

function Shell({ session, view, onLogout }: { session: Session; view: View; onLogout: () => void }) {
  const [sidebarOpen, setSidebarOpen] = useState(false)
  const [configClosed, setConfigClosed] = useState(false)
  const [usersClosed, setUsersClosed] = useState(false)
  const [message, setMessage] = useState('')
  const active = view.name === 'story' ? 'stories' : view.name === 'user' ? 'users' : view.name
  const pageName = menu.find(item => item.path === active)?.label || '工作台'
  const configOpen = active === 'app-config' && !configClosed
  const usersOpen = active === 'users' && !usersClosed
  const breadcrumbPageName = view.name === 'users' ? '用户列表' : view.name === 'user' ? '用户详情' : pageName
  return <div className="app-shell">
    {sidebarOpen && <button className="mobile-scrim" aria-label="关闭菜单" onClick={() => setSidebarOpen(false)} />}
    <aside className={`sidebar ${sidebarOpen ? 'sidebar-open' : ''}`}>
      <div className="brand"><span className="brand-mark"><BookOpen size={21}/></span><span>绘本工作台</span></div>
      <div className="sidebar-kicker">内容运营</div>
      <nav aria-label="主菜单">{menu.filter(item => can(session.user, item.permission)).map(item => {
        const Icon = item.icon
        if (item.path === 'app-config') return <div className="nav-group" key={item.path}>
          <button type="button" className={`nav-link nav-parent ${active === item.path ? 'active' : ''}`} aria-expanded={configOpen} aria-controls="app-config-submenu" onClick={() => { if (active === 'app-config') setConfigClosed(closed => !closed); else if (navigate('/app-config/tab-bar')) setConfigClosed(false) }}><Icon size={19}/><span>{item.label}</span>{configOpen ? <ChevronDown size={15}/> : <ChevronRight size={15}/>}</button>
          {configOpen && <div className="nav-submenu" id="app-config-submenu">{appConfigMenu.map(section => <a key={section.id} className={`nav-sublink ${active === 'app-config' && findAppConfigSection(view.id).id === section.id ? 'active' : ''}`} href={`#/app-config/${section.id}`} onClick={event => { event.preventDefault(); if (navigate(`/app-config/${section.id}`)) setSidebarOpen(false) }}>{section.label}</a>)}</div>}
        </div>
        if (item.path === 'users') return <div className="nav-group" key={item.path}>
          <button type="button" className={`nav-link nav-parent ${active === item.path ? 'active' : ''}`} aria-expanded={usersOpen} aria-controls="users-submenu" onClick={() => { if (active === item.path) setUsersClosed(closed => !closed); else if (navigate('/users')) setUsersClosed(false) }}><Icon size={19}/><span>{item.label}</span>{usersOpen ? <ChevronDown size={15}/> : <ChevronRight size={15}/>}</button>
          {usersOpen && <div className="nav-submenu" id="users-submenu"><a className={`nav-sublink ${view.name === 'users' || view.name === 'user' ? 'active' : ''}`} href="#/users" onClick={event => { event.preventDefault(); if (navigate('/users')) setSidebarOpen(false) }}>用户列表</a></div>}
        </div>
        return <a key={item.path} className={`nav-link ${active === item.path ? 'active' : ''}`} href={`#/${item.path}`} onClick={event => { event.preventDefault(); if (navigate(`/${item.path}`)) setSidebarOpen(false) }}><Icon size={19}/><span>{item.label}</span>{active === item.path && <span className="nav-indicator"/>}</a>
      })}</nav>
      <div className="sidebar-bottom"><div className="workspace-note"><LayoutDashboard size={18}/><span>内容发布与管理</span></div>
        <div className="user-chip"><div className="avatar">{session.user.name?.slice(0, 1) || '管'}</div><div><strong>{session.user.name || '管理员'}</strong><span>{session.user.role}</span></div><button title="退出登录" aria-label="退出登录" onClick={() => { if (confirmNavigation()) onLogout() }}><LogOut size={18}/></button></div>
      </div>
    </aside>
    <div className="main-column"><header className="topbar"><button className="icon-button mobile-menu" aria-label="打开菜单" onClick={() => setSidebarOpen(true)}><Menu size={22}/></button><div className="breadcrumb"><span>内容管理</span><ChevronRight size={15}/>{view.name === 'app-config' ? <><span>{pageName}</span><ChevronRight size={15}/><strong>{findAppConfigSection(view.id).label}</strong></> : <strong>{breadcrumbPageName}</strong>}</div><div className="topbar-right"><span className="env-pill"><span/>{import.meta.env.DEV ? '开发环境' : '管理后台'}</span><span className="topbar-user">{session.user.name || '管理员'}</span></div></header>
      <main className="main-content">
        {message && <div className="error-box page-message" role="alert">{message}<button onClick={() => setMessage('')} aria-label="关闭提示"><X size={16}/></button></div>}
        {view.name === 'stories' && can(session.user, 'stories:read') && <Stories user={session.user} onError={setMessage}/>}
        {view.name === 'story' && view.id && can(session.user, 'stories:read') && <StoryEditor key={view.id} id={view.id} user={session.user} onError={setMessage}/>}
        {view.name === 'assets' && can(session.user, 'assets:read') && <Assets user={session.user} onError={setMessage}/>}
        {view.name === 'taxonomies' && can(session.user, 'stories:read') && <TaxonomiesPage user={session.user} onError={setMessage}/>}
        {view.name === 'featured' && can(session.user, 'stories:read') && <Featured user={session.user} onError={setMessage}/>}
        {view.name === 'users' && can(session.user, 'users:read') && <Users onError={setMessage}/>}
        {view.name === 'user' && view.id && can(session.user, 'users:read') && <UserDetail key={view.id} id={view.id} user={session.user} onError={setMessage}/>}
        {view.name === 'app-config' && can(session.user, 'app-config:read') && <AppConfig section={findAppConfigSection(view.id).id} user={session.user} onError={setMessage}/>}
        {!menu.some(item => item.path === active && can(session.user, item.permission)) && <div className="empty-state"><FolderOpen size={36}/><h2>暂无可访问的内容</h2><p>请联系管理员开通对应权限。</p></div>}
      </main></div>
  </div>
}

export default function App() {
  const [session, setSession] = useState<Session | null>(() => readSession())
  const [view, setView] = useState<View>(() => route())
  const [checking, setChecking] = useState(!!readSession())
  useEffect(() => {
    const updateRoute = (event: HashChangeEvent) => {
      if (!consumeNavigationApproval() && !confirmNavigation()) {
        window.history.pushState(null, '', event.oldURL)
        return
      }
      setView(route())
    }
    const updateSession = () => setSession(readSession())
    window.addEventListener('hashchange', updateRoute)
    window.addEventListener('admin-session-change', updateSession)
    if (readSession()) authApi.me().then(result => {
      const current = readSession()
      if (current) {
        const updated = { ...current, user: result.data }
        saveSession(updated)
        setSession(updated)
      }
    }).catch(err => { if (err instanceof ApiError && err.status === 401) setSession(null) }).finally(() => setChecking(false))
    return () => { window.removeEventListener('hashchange', updateRoute); window.removeEventListener('admin-session-change', updateSession) }
  }, [])
  if (checking) return <div className="screen-loading">正在打开工作台…</div>
  if (!session) return <Login onLogin={setSession}/>
  return <Shell session={session} view={view} onLogout={() => { authApi.logout().catch(() => {}).finally(() => setSession(null)) }}/>
}

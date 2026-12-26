import { useEffect, useState } from 'react'
import { ArrowDown, ArrowUp, LayoutGrid, RotateCcw, Save } from 'lucide-react'
import { api, publicApi } from './api'
import { can } from './navigation'
import { findAppConfigSection } from './appConfigMenu'
import type { AppConfigSection } from './appConfigMenu'
import type { AdminUser, AppSection, HomeLayoutConfig, LearningLayoutConfig, ProfileItem, ProfileLayoutConfig, TabBarConfig, TabBarItem } from './types'
import './AppConfig.css'
import { IconPicker } from './IconPicker'
import { miniProgramBuildConfig, prettyConfig } from './configCoverage'

type Configs = { tabBar: TabBarConfig; home: HomeLayoutConfig; learning: LearningLayoutConfig; profile: ProfileLayoutConfig }
type ConfigKey = keyof Configs
const configs: { key: ConfigKey; path: string }[] = [
  { key: 'tabBar', path: 'tab-bar' },
  { key: 'home', path: 'home-layout' },
  { key: 'learning', path: 'learning-layout' },
  { key: 'profile', path: 'profile-layout' },
]
const labels: Record<string, string> = {
  'pages/index/index': '首页', 'pages/category/category': '分类', 'pages/learning/learning': '学习', 'pages/profile/profile': '我的',
  search: '搜索框', continueReading: '继续阅读', categories: '分类导航', featured: '推荐绘本', hotStories: '热门绘本', ageGroups: '年龄推荐',
  stats: '学习统计', progress: '学习进度', recentChars: '最近学习', achievements: '成就勋章', dailyTip: '每日建议',
  userCard: '用户资料', quickActions: '快捷入口', menu: '功能菜单', logout: '退出登录（保留区块）', version: '版本信息',
  favorites: '我的收藏', history: '阅读历史', downloads: '我的下载', notifications: '消息通知', settings: '设置', storyEndTest: '结尾页测试', feedback: '帮助与反馈', contact: '联系我们', about: '关于我们',
}
const sectionIconDefaults: Record<string, string> = {
  search: '🔍', continueReading: '📖', categories: '🗂️', featured: '✨', hotStories: '🔥', ageGroups: '👶',
  progress: '📊', recentChars: '✨', achievements: '🏅', dailyTip: '💡',
}
const legacySectionTitles: Record<string, string> = {
  continueReading: '📖 继续阅读', hotStories: '🔥 热门绘本', ageGroups: '👶 按年龄推荐',
  progress: '📊 学习进度', recentChars: '✨ 最近学习', achievements: '🏅 成就勋章',
}
const linkPages = ['/pages/index/index', '/pages/category/category', '/pages/learning/learning', '/pages/profile/profile', '/pages/search/search', '/pages/favorites/favorites', '/pages/history/history', '/pages/character-list/character-list', '/pages/settings/settings', '/pages/feedback/feedback', '/pages/notifications/notifications', '/pages/downloads/downloads', '/pages/story-end-test/story-end-test']
function validLink(value: string) {
  if (!value) return true
  if (value.trim() !== value || [...value].length > 500) return false
  if (value.startsWith('/pages/')) return linkPages.includes(value)
  try { const url = new URL(value); return url.protocol === 'https:' && !!url.hostname && !url.username && !url.password && (!url.port || url.port === '443') && !/[\s@\\]/.test(value) }
  catch { return false }
}
const clone = <T,>(value: T): T => structuredClone(value)
function move<T>(items: T[], index: number, offset: number): T[] {
  const next = [...items]
  const target = index + offset
  if (target < 0 || target >= next.length) return next
  ;[next[index], next[target]] = [next[target], next[index]]
  return next
}
function patchRow<T>(rows: T[], index: number, patch: Partial<T>): T[] { return rows.map((row, i) => i === index ? { ...row, ...patch } : row) }
function charLength(value: string) { return [...value.trim()].length }
function normalizeSectionIcons(sections: AppSection[]): AppSection[] {
  return sections.map(section => {
    const prefixIcon = section.icon && section.title.startsWith(section.icon + ' ')
      ? section.icon
      : !section.icon ? [...new Set([...Object.values(sectionIconDefaults), '🌟'])].find(icon => section.title.startsWith(icon + ' ')) || '' : ''
    const legacyTitle = legacySectionTitles[section.key]
    return { ...section,
      icon: section.icon || prefixIcon || sectionIconDefaults[section.key] || '',
      title: prefixIcon ? section.title.slice(prefixIcon.length).trim() : section.title === legacyTitle ? section.title.replace(/^[^\s]+\s+/, '') : section.title,
    }
  })
}

function sectionValue(configs: Configs, section: AppConfigSection): unknown {
  if (section === 'tab-bar') return configs.tabBar
  if (section === 'home') return configs.home
  if (section === 'learning') return configs.learning
  if (section === 'profile-sections') return configs.profile.sections
  if (section === 'quick-actions') return configs.profile.quickActions
  if (section === 'menu-items') return configs.profile.menuItems
  return { versionText: configs.profile.versionText, contactText: configs.profile.contactText, aboutText: configs.profile.aboutText }
}

function copyProfileSection(target: ProfileLayoutConfig, source: ProfileLayoutConfig, section: AppConfigSection): ProfileLayoutConfig {
  if (section === 'profile-sections') return { ...target, sections: clone(source.sections) }
  if (section === 'quick-actions') return { ...target, quickActions: clone(source.quickActions) }
  if (section === 'menu-items') return { ...target, menuItems: clone(source.menuItems) }
  if (section === 'page-copy') return { ...target, versionText: source.versionText, contactText: source.contactText, aboutText: source.aboutText }
  return target
}

function validate(key: ConfigKey, config: Configs[ConfigKey]): string {
  if (key === 'tabBar') {
    const x = config as TabBarConfig
    if (![x.backgroundColor, x.color, x.selectedColor].every(value => /^#[0-9a-fA-F]{6}$/.test(value))) return '颜色须使用 #RRGGBB 格式。'
    if (!x.items.find(item => item.pagePath === 'pages/index/index')?.enabled) return '首页入口必须启用。'
    if (x.items.filter(item => item.enabled).length < 2) return '至少启用两个底部菜单。'
    if (x.items.some(item => charLength(item.text) < 1 || charLength(item.text) > 8 || [...item.icon].length > 8)) return '菜单名称需为 1–8 字，图标最多 8 字。'
    if (x.items.some(item => !validLink(item.linkUrl || ''))) return '跳转链接只能填写已打包的小程序页面路径或 HTTPS 地址，最多 500 字。'
  }
  if (key === 'home' || key === 'learning' || key === 'profile') {
    const sections = (config as HomeLayoutConfig).sections
    if (!sections.some(section => section.enabled)) return '至少启用一个模块。'
    if (sections.some(section => charLength(section.title) > 30 || [...(section.icon || '')].length > 8)) return '模块标题最多 30 字，图标最多 8 字。'
    if (key === 'home' && sections.some(section => section.key !== 'categories' && !section.title.trim())) return '首页模块标题不能为空。'
    if (key === 'learning' && sections.some(section => section.key !== 'stats' && !section.title.trim())) return '学习模块标题不能为空。'
  }
  if (key === 'learning') {
    const tip = (config as LearningLayoutConfig).dailyTip
    if (!tip.trim() || [...tip].length > 200) return '每日建议需为 1–200 字。'
  }
  if (key === 'profile') {
    const x = config as ProfileLayoutConfig
    if ([...x.quickActions, ...x.menuItems].some(item => charLength(item.title) < 1 || charLength(item.title) > 20 || charLength(item.icon) < 1 || [...item.icon].length > 8)) return '入口名称需为 1–20 字，图标需为 1–8 字。'
    if ([...x.quickActions, ...x.menuItems].some(item => !validLink(item.linkUrl || ''))) return '链接只能填写已打包的小程序页面路径或 HTTPS 地址，最多 500 字。'
    if ([x.versionText, x.contactText, x.aboutText].some(value => !value.trim() || [...value].length > 500)) return '版本、联系和关于文案需为 1–500 字。'
  }
  return ''
}

function RowActions({ index, length, onMove, disabled }: { index: number; length: number; onMove: (offset: number) => void; disabled: boolean }) {
  return <div className="config-row-actions"><button type="button" title="上移" aria-label="上移" disabled={disabled || index === 0} onClick={() => onMove(-1)}><ArrowUp size={16}/></button><button type="button" title="下移" aria-label="下移" disabled={disabled || index === length - 1} onClick={() => onMove(1)}><ArrowDown size={16}/></button></div>
}

function Toggle({ checked, onChange, disabled, title }: { checked: boolean; onChange: (value: boolean) => void; disabled: boolean; title: string }) {
  return <label className="config-toggle"><input type="checkbox" checked={checked} onChange={event => onChange(event.target.checked)} disabled={disabled} aria-label={`${title}显示`}/><span>{checked ? '显示' : '隐藏'}</span></label>
}

export function AppConfig({ section, user, onError }: { section: AppConfigSection; user: AdminUser; onError: (message: string) => void }) {
  const page = findAppConfigSection(section)
  const active: ConfigKey = page.config === 'overview' ? 'tabBar' : page.config
  const [drafts, setDrafts] = useState<Configs | null>(null)
  const [saved, setSaved] = useState<Configs | null>(null)
  const [loadedFor, setLoadedFor] = useState<AppConfigSection | null>(null)
  const loading = section !== 'coverage' && loadedFor !== section
  const [saving, setSaving] = useState(false)
  const [notice, setNotice] = useState<{ section: AppConfigSection; text: string } | null>(null)
  const currentNotice = notice?.section === section ? notice.text : ''
  function showNotice(text: string) { setNotice({ section, text }) }
  const editable = can(user, 'app-config:write')
  useEffect(() => {
    if (section === 'coverage') return
    let mounted = true
    Promise.all(configs.map(config => api<Configs[ConfigKey]>(`/app-config/${config.path}`))).then(results => {
      if (!mounted) return
      const loaded = Object.fromEntries(configs.map((config, index) => [config.key, results[index].data])) as Configs
      loaded.tabBar.items = loaded.tabBar.items.map(item => ({ ...item, linkUrl: item.linkUrl || `/${item.pagePath}` }))
      loaded.home.sections = normalizeSectionIcons(loaded.home.sections)
      loaded.learning.sections = normalizeSectionIcons(loaded.learning.sections)
      setDrafts(clone(loaded)); setSaved(loaded)
    }).catch(error => { if (mounted) onError(error.message) }).finally(() => { if (mounted) setLoadedFor(section) })
    return () => { mounted = false }
  }, [onError, section])
  function update<K extends ConfigKey>(key: K, value: Configs[K]) {
    setDrafts(current => current ? { ...current, [key]: value } : current)
    setNotice(null)
  }
  function updateTab(index: number, patch: Partial<TabBarItem>) { if (drafts) update('tabBar', { ...drafts.tabBar, items: patchRow(drafts.tabBar.items, index, patch) }) }
  function moveTab(index: number, offset: number) { if (drafts) update('tabBar', { ...drafts.tabBar, items: move(drafts.tabBar.items, index, offset) }) }
  function updateSection(key: 'home' | 'learning' | 'profile', index: number, patch: Partial<AppSection>) { if (drafts) update(key, { ...drafts[key], sections: patchRow(drafts[key].sections, index, patch) }) }
  function moveSection(key: 'home' | 'learning' | 'profile', index: number, offset: number) { if (drafts) update(key, { ...drafts[key], sections: move(drafts[key].sections, index, offset) }) }
  function updateProfileItem(field: 'quickActions' | 'menuItems', index: number, patch: Partial<ProfileItem>) { if (drafts) update('profile', { ...drafts.profile, [field]: patchRow(drafts.profile[field], index, patch) }) }
  function moveProfileItem(field: 'quickActions' | 'menuItems', index: number, offset: number) { if (drafts) update('profile', { ...drafts.profile, [field]: move(drafts.profile[field], index, offset) }) }
  const current = drafts && saved ? active === 'profile' ? copyProfileSection(saved.profile, drafts.profile, section) : drafts[active] : null
  const dirty = drafts && saved ? JSON.stringify(sectionValue(drafts, section)) !== JSON.stringify(sectionValue(saved, section)) : false
  const invalid = current ? validate(active, current) : ''
  const jsonFiles = miniProgramBuildConfig.files
  const registeredPages = (jsonFiles['app.json']?.pages as string[]) || []
  function undo() {
    if (!drafts || !saved) return
    if (active === 'profile') update('profile', copyProfileSection(drafts.profile, saved.profile, section))
    else update(active, clone(saved[active]))
  }
  async function save() {
    if (!drafts || !saved || !dirty || invalid || !editable || !current) return
    setSaving(true); setNotice(null)
    const config = configs.find(item => item.key === active)!
    try {
      const result = await api<Configs[ConfigKey]>(`/app-config/${config.path}`, { method: 'PUT', body: current })
      const publicResult = await publicApi<Configs[ConfigKey]>(`/app-config/${config.path}`)
      if (JSON.stringify(result.data) !== JSON.stringify(publicResult.data)) {
        showNotice('保存成功，但公开接口返回的配置与保存内容不一致，请刷新后检查。')
        return
      }
      setSaved(previous => previous ? { ...previous, [active]: result.data } : previous)
      setDrafts(previous => previous ? { ...previous, [active]: active === 'profile'
        ? copyProfileSection(previous.profile, result.data as ProfileLayoutConfig, section)
        : clone(result.data) } : previous)
      showNotice('已保存并确认小程序公开接口返回最新配置。')
    } catch (error) { onError(error instanceof Error ? error.message : '保存配置失败') }
    finally { setSaving(false) }
  }
  if (section === 'coverage') return <>
    <div className="page-heading"><div><span className="eyebrow">小程序配置 / {page.label}</span><h1>{page.label}</h1><p>{page.description}</p></div></div>
    <div className="config-note">后台可下发的动态配置可在左侧列表编辑；以下列出目前由小程序工程固定或保存在用户设备的配置，便于核对覆盖范围。</div>
    <section className="surface config-panel"><div className="config-section-title"><LayoutGrid size={19}/><div><h2>后台已管理并下发</h2><p>通过服务端公开配置接口读取，小程序运行时使用。</p></div></div><div className="config-coverage-grid">{[
      ['底部导航', '顺序、名称、图标、显隐、跳转链接、颜色'],
      ['首页布局', '区块顺序、标题、图标、显隐'],
      ['学习页布局', '区块顺序、标题、图标、显隐、每日建议'],
      ['个人页布局', '区块顺序、快捷入口、功能菜单、图标、链接和页面文案'],
      ['内容数据', '绘本、分类字典、首页推荐及素材由内容管理模块维护'],
    ].map(([title, detail]) => <article className="config-coverage-card" key={title}><strong>{title}</strong><p>{detail}</p><span>后台可管理</span></article>)}</div></section>
    <section className="surface config-panel"><div className="config-section-title"><div><h2>小程序工程固定配置</h2><p>直接读取 miniapp 工程中的公开 JSON 配置文件；变更源码后后台总览会同步更新，这些内容仍需随小程序版本发布。</p></div></div>
      <div className="config-source-list">{Object.entries(jsonFiles).filter(([path]) => !path.startsWith('pages/')).map(([path, value]) => <details className="config-source-details" key={path}><summary><strong>{path}</strong><span>{path === 'app.json' ? `${registeredPages.length} 个注册页面` : '工程配置'}</span></summary><pre>{prettyConfig(value)}</pre></details>)}</div>
    </section>
    <section className="surface config-panel"><div className="config-section-title"><div><h2>页面级配置</h2><p>读取 pages 目录中的全部页面 JSON，展示页面导航栏、下拉刷新、滚动和组件覆盖项。</p></div></div>
      <div className="config-source-list">{Object.entries(jsonFiles).filter(([path]) => path.startsWith('pages/')).map(([path, value]) => <details className="config-source-details" key={path}><summary><strong>{path}</strong><span>页面配置</span></summary><pre>{prettyConfig(value)}</pre></details>)}</div>
      <details className="config-source-details"><summary><strong>已注册页面清单</strong><span>{registeredPages.length} 个页面，顺序来自 app.json</span></summary><pre>{prettyConfig(registeredPages)}</pre></details>
    </section>
    <section className="surface config-panel"><div className="config-section-title"><div><h2>运行常量与本地设置默认值</h2><p>运行阈值和默认偏好通过共享 JSON 提供给小程序与后台总览；用户实际偏好仍只保存在本机。</p></div></div>
      <div className="config-source-list"><details className="config-source-details"><summary><strong>utils/environment.js</strong><span>当前接口环境及各环境 API 地址</span></summary><pre>{prettyConfig(miniProgramBuildConfig.environment)}</pre></details><details className="config-source-details"><summary><strong>utils/runtimeConfig.js</strong><span>存储键、分页、搜索、学习目标、请求与下载限制</span></summary><pre>{prettyConfig(miniProgramBuildConfig.runtime)}</pre></details><details className="config-source-details"><summary><strong>utils/layoutDefaults.js</strong><span>服务端配置不可用时使用的布局、入口和文案回退值</span></summary><pre>{prettyConfig(miniProgramBuildConfig.layoutDefaults)}</pre></details><details className="config-source-details"><summary><strong>utils/settingsDefaults.js</strong><span>字号、自动播放、拼音与英文显示默认值</span></summary><pre>{prettyConfig(miniProgramBuildConfig.settingsDefaults)}</pre></details></div>
    </section>
  </>
  function renderSections(key: 'home' | 'learning' | 'profile') {
    if (!drafts) return null
    return <div className="config-rows">{drafts[key].sections.map((section, index) => <div className="config-row" key={section.key}>
      <span className="config-rank">{String(index + 1).padStart(2, '0')}</span><div className="config-row-main"><strong>{labels[section.key] || section.key}</strong><small>{section.key}</small></div>
      {((key !== 'profile' && section.key !== 'stats') || (key === 'profile' && ['quickActions', 'menu'].includes(section.key))) && <label className="config-inline-field">显示标题<input value={section.title} maxLength={30} disabled={!editable} onChange={event => updateSection(key, index, { title: event.target.value })}/></label>}
      {key !== 'profile' && <IconPicker value={section.icon || ''} disabled={!editable} title={labels[section.key] || section.key} onChange={icon => updateSection(key, index, { icon })}/>}
      {key === 'profile' && section.key === 'logout' && <span className="config-reserved">当前小程序不展示</span>}
      <Toggle title={labels[section.key] || section.key} checked={section.enabled} disabled={!editable || (key === 'profile' && section.key === 'logout')} onChange={value => updateSection(key, index, { enabled: value })}/>
      <RowActions index={index} length={drafts[key].sections.length} disabled={!editable || (key === 'profile' && section.key === 'logout')} onMove={offset => moveSection(key, index, offset)}/>
    </div>)}</div>
  }
  function renderProfileItems(field: 'quickActions' | 'menuItems') {
    if (!drafts) return null
    return <div className="config-rows">{drafts.profile[field].map((item, index) => <div className="config-row" key={item.key}>
      <span className="config-rank">{String(index + 1).padStart(2, '0')}</span><div className="config-row-main"><strong>{labels[item.key] || item.key}</strong><small>{item.key}</small></div>
      <IconPicker value={item.icon} disabled={!editable} title={labels[item.key] || item.key} onChange={icon => updateProfileItem(field, index, { icon })}/>
      <label className="config-inline-field">显示名称<input value={item.title} maxLength={20} disabled={!editable} onChange={event => updateProfileItem(field, index, { title: event.target.value })}/></label>
      <Toggle title={labels[item.key] || item.key} checked={item.enabled} disabled={!editable} onChange={value => updateProfileItem(field, index, { enabled: value })}/>
      <RowActions index={index} length={drafts.profile[field].length} disabled={!editable} onMove={offset => moveProfileItem(field, index, offset)}/>
      <label className="config-link-field">跳转链接（可选）<input list="config-link-suggestions" value={item.linkUrl || ''} maxLength={500} disabled={!editable} placeholder="/pages/... 或 https://...；留空使用原功能" onChange={event => updateProfileItem(field, index, { linkUrl: event.target.value })}/></label>
    </div>)}</div>
  }
  return <>
    <div className="page-heading"><div><span className="eyebrow">小程序配置 / {page.label}</span><h1>{page.label}</h1><p>{page.description}</p></div>{editable && <div className="config-heading-actions"><button className="button ghost" disabled={!dirty || saving || !saved} onClick={undo}><RotateCcw size={16}/>撤销本列表修改</button><button className="button primary" disabled={!dirty || saving || !!invalid} onClick={save}><Save size={16}/>{saving ? '保存中…' : '保存并下发'}</button></div>}</div>
    {loading && <div className="surface config-loading">正在读取小程序配置…</div>}
    {!loading && !drafts && <div className="surface config-loading">配置加载失败，请刷新页面重试。</div>}
    {drafts && <><div className="config-note">固定页面和模块不可新增；修改顺序或隐藏后，小程序将按下发配置展示。</div>
      {currentNotice && <div className={currentNotice.startsWith('已保存') ? 'success-box' : 'error-box'} role="status">{currentNotice}</div>}
      {invalid && dirty && <div className="error-box" role="alert">{invalid}</div>}
      {section === 'tab-bar' && <><section className="surface config-panel"><datalist id="tab-link-suggestions">{linkPages.map(path => <option key={path} value={path}>{labels[path] || path}</option>)}</datalist><div className="config-section-title"><LayoutGrid size={19}/><div><h2>底部导航列表</h2><p>首页必须显示，至少显示两个入口；链接默认回显对应页面路径。</p></div></div><div className="config-rows">{drafts.tabBar.items.map((item, index) => <div className="config-row" key={item.pagePath}>
        <span className="config-rank">{String(index + 1).padStart(2, '0')}</span><div className="config-row-main"><strong>{labels[item.pagePath]}</strong><small>{item.pagePath}</small></div>
        <IconPicker value={item.icon} disabled={!editable} title={labels[item.pagePath] || item.pagePath} onChange={icon => updateTab(index, { icon })}/>
        <label className="config-inline-field">显示名称<input value={item.text} maxLength={8} disabled={!editable} onChange={event => updateTab(index, { text: event.target.value })}/></label>
        <Toggle title={labels[item.pagePath]} checked={item.enabled} disabled={!editable || item.pagePath === 'pages/index/index'} onChange={value => updateTab(index, { enabled: value })}/>
        <RowActions index={index} length={drafts.tabBar.items.length} disabled={!editable} onMove={offset => moveTab(index, offset)}/>
        <label className="config-link-field">跳转链接<input list="tab-link-suggestions" value={item.linkUrl || `/${item.pagePath}`} maxLength={500} disabled={!editable} placeholder="/pages/... 或 https://..." onChange={event => updateTab(index, { linkUrl: event.target.value })}/></label>
      </div>)}</div></section><section className="surface config-panel"><div className="config-section-title"><h2>导航颜色</h2></div><div className="config-colors">{([['backgroundColor', '背景色'], ['color', '普通文字'], ['selectedColor', '选中颜色']] as const).map(([field, label]) => <div className="config-color-control" key={field}><span>{label}</span><div><input type="color" aria-label={`${label}颜色选择器`} value={/^#[0-9a-fA-F]{6}$/.test(drafts.tabBar[field]) ? drafts.tabBar[field] : '#ffffff'} disabled={!editable} onChange={event => update('tabBar', { ...drafts.tabBar, [field]: event.target.value })}/><input type="text" aria-label={`${label} HEX 色值`} value={drafts.tabBar[field]} maxLength={7} disabled={!editable} onChange={event => update('tabBar', { ...drafts.tabBar, [field]: event.target.value })}/></div></div>)}</div></section></>}
      {section === 'home' && <section className="surface config-panel"><div className="config-section-title"><h2>首页模块列表</h2><p>模块内容由当前绘本与分类数据提供。关闭模块后，小程序首页不会展示。</p></div>{renderSections('home')}</section>}
      {section === 'learning' && <><section className="surface config-panel"><div className="config-section-title"><h2>学习页模块列表</h2><p>最近学习和成就没有数据时，小程序会自动隐藏。</p></div>{renderSections('learning')}</section><section className="surface config-panel"><div className="config-section-title"><h2>每日学习建议</h2></div><textarea className="config-textarea" maxLength={200} value={drafts.learning.dailyTip} disabled={!editable} onChange={event => update('learning', { ...drafts.learning, dailyTip: event.target.value })}/><small className="config-char-count">{[...drafts.learning.dailyTip].length} / 200 字</small></section></>}
      {section === 'profile-sections' && <section className="surface config-panel"><div className="config-section-title"><h2>我的页面区块列表</h2><p>控制个人资料、快捷入口、功能菜单等区块的展示顺序。</p></div>{renderSections('profile')}</section>}
      {(section === 'quick-actions' || section === 'menu-items') && <><datalist id="config-link-suggestions">{linkPages.map(path => <option key={path} value={path}>{labels[path] || path}</option>)}</datalist><section className="surface config-panel"><div className="config-section-title"><h2>{page.label}列表</h2><p>{section === 'quick-actions' ? '链接留空时沿用原点击功能。HTTPS 网页需先在微信小程序后台配置对应业务域名。' : '可选择已打包的小程序页面路径，或填写已配置业务域名的 HTTPS 网页。'}</p></div>{renderProfileItems(section === 'quick-actions' ? 'quickActions' : 'menuItems')}</section></>}
      {section === 'page-copy' && <section className="surface config-panel config-copy-panel">
        <div className="config-section-title"><div><h2>页面文案</h2><p>维护“我的”页面展示的版本信息，以及联系我们和关于我们弹窗内容。</p></div></div>
        <div className="config-copy-list">{([
          ['versionText', '版本显示', '展示在“我的”页面底部，建议填写当前版本号。'],
          ['contactText', '联系我们', '用户点击“联系我们”后展示，支持换行。'],
          ['aboutText', '关于我们', '用户点击“关于我们”后展示，支持换行。'],
        ] as const).map(([field, label, hint], index) => <article className="config-copy-card" key={field}>
          <div className="config-copy-card-heading"><span className="config-copy-index">{String(index + 1).padStart(2, '0')}</span><div><h3>{label}</h3><p>{hint}</p></div></div>
          <label className="config-copy-editor"><span className="sr-only">{label}文案</span><textarea value={drafts.profile[field]} maxLength={500} disabled={!editable} onChange={event => update('profile', { ...drafts.profile, [field]: event.target.value })} placeholder="输入要展示的内容"/></label>
          <div className="config-copy-footer"><span>支持纯文本与换行</span><small>{[...drafts.profile[field]].length} / 500 字</small></div>
        </article>)}</div>
      </section>}
    </>}
  </>
}

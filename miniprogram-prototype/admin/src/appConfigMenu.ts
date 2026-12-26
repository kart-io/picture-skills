export const appConfigMenu = [
  { id: 'coverage', label: '配置覆盖总览', config: 'overview', description: '查看后台已管理、构建固定及用户本地保存的配置范围。' },
  { id: 'tab-bar', label: '底部菜单', config: 'tabBar', description: '调整底部导航的顺序、名称、图标和颜色。' },
  { id: 'home', label: '首页模块', config: 'home', description: '调整首页区块的顺序、显隐、标题和图标。' },
  { id: 'learning', label: '学习页模块', config: 'learning', description: '调整学习模块的顺序、显隐、标题、图标及每日建议。' },
  { id: 'profile-sections', label: '我的页面区块', config: 'profile', description: '调整个人页区块的展示顺序。' },
  { id: 'quick-actions', label: '快捷入口', config: 'profile', description: '配置个人页快捷入口及跳转链接。' },
  { id: 'menu-items', label: '功能菜单', config: 'profile', description: '配置个人页功能菜单及跳转链接。' },
  { id: 'page-copy', label: '页面文案', config: 'profile', description: '配置个人页的版本、联系和关于文案。' },
] as const

export type AppConfigSection = typeof appConfigMenu[number]['id']
export type AppConfigKey = typeof appConfigMenu[number]['config']

export function findAppConfigSection(id?: string) {
  return appConfigMenu.find(item => item.id === id) || appConfigMenu[0]
}

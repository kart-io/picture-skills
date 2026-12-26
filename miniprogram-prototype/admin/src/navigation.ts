import type { AdminUser } from './types'
import { createNavigationGuard } from './navigationGuard.mjs'

const navigationGuard = createNavigationGuard(
  () => window.location.hash,
  path => { window.location.hash = path },
)

export function registerNavigationGuard(guard: () => boolean) {
  return navigationGuard.register(guard)
}

export function confirmNavigation() {
  return navigationGuard.confirm()
}

export function consumeNavigationApproval() {
  return navigationGuard.consumeApproval()
}

export function navigate(path: string, bypassGuard = false) {
  return navigationGuard.navigate(path, bypassGuard)
}

export function can(user: AdminUser, permission: string) {
  return user.permissions.includes('*') || user.permissions.includes(permission)
}

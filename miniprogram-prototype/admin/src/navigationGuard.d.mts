export function createNavigationGuard(
  getHash: () => string,
  setHash: (path: string) => void,
): {
  register: (guard: () => boolean) => () => void
  confirm: () => boolean
  navigate: (path: string, bypassGuard?: boolean) => boolean
  consumeApproval: () => boolean
}

export function createNavigationGuard(getHash, setHash) {
  let guard = null
  let approvedHash = null

  return {
    register(nextGuard) {
      guard = nextGuard
      return () => {
        if (guard === nextGuard) guard = null
      }
    },
    confirm() {
      return !guard || guard()
    },
    navigate(path, bypassGuard = false) {
      const normalizedPath = path.startsWith('#') ? path.slice(1) : path
      const nextHash = `#${normalizedPath}`
      if (getHash() === nextHash) return true
      if (!bypassGuard && guard && !guard()) return false
      approvedHash = nextHash
      setHash(normalizedPath)
      return true
    },
    consumeApproval() {
      if (approvedHash !== getHash()) return false
      approvedHash = null
      return true
    },
  }
}

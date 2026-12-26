export function queryChanged(current, next) {
  const keys = new Set([...Object.keys(current), ...Object.keys(next)])
  return [...keys].some(key => current[key] !== next[key])
}

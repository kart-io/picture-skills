import runtimeConfigRaw from '../../miniapp/utils/runtimeConfig.js?raw'
import settingsDefaultsRaw from '../../miniapp/utils/settingsDefaults.js?raw'
import layoutDefaultsRaw from '../../miniapp/utils/layoutDefaults.js?raw'
import environmentConfigRaw from '../../miniapp/utils/environment.js?raw'

const jsonConfigFiles = import.meta.glob([
  '../../miniapp/**/*.json',
  '!../../miniapp/project.private.config.json',
], {
  eager: true,
  query: '?raw',
  import: 'default',
}) as Record<string, string>

function parse<T>(raw: string): T {
  return JSON.parse(raw) as T
}

function parseModuleConfig<T>(raw: string): T {
  const body = raw.trim().replace(/^module\.exports\s*=\s*/, '').replace(/;\s*$/, '')
  return JSON.parse(body) as T
}

export const miniProgramBuildConfig = {
  files: Object.fromEntries(Object.entries(jsonConfigFiles)
    .filter(([path]) => !path.endsWith('/project.private.config.json'))
    .sort(([left], [right]) => left.localeCompare(right))
    .map(([path, raw]) => [path.replace('../../miniapp/', ''), parse<Record<string, unknown>>(raw)])),
  environment: parseModuleConfig<Record<string, unknown>>(environmentConfigRaw),
  runtime: parseModuleConfig<Record<string, unknown>>(runtimeConfigRaw),
  settingsDefaults: parseModuleConfig<Record<string, unknown>>(settingsDefaultsRaw),
  layoutDefaults: parseModuleConfig<Record<string, unknown>>(layoutDefaultsRaw),
}

export function prettyConfig(value: unknown) {
  return JSON.stringify(value, null, 2)
}

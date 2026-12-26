import type { Story } from './types'

const labels: Record<string, string> = { draft: '草稿', published: '已发布', unpublished: '已下架', archived: '已归档' }
export function Status({ value }: { value: Story['status'] }) {
  return <span className={`status status-${value}`}><i />{labels[value] || value}</span>
}

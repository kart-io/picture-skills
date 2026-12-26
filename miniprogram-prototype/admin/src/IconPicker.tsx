import { useEffect, useRef, useState } from 'react'
import { ChevronDown } from 'lucide-react'

const iconGroups = [
  { label: '常用导航', icons: ['⌂', '▦', '✎', '◉', '🏠', '🏡', '🏘️', '🏢', '🏬', '🏫', '👤', '👥', '🧑', '👶', '🔍', '🔎', '📖', '⭐', '🌟', '✨', '💫', '❤️', '💖', '💝', '🔔', '🔕', '⚙️', '📊', '📈', '📉', '🧭', '☰', '➕', '➖', '✅', '❌'] },
  { label: '阅读学习', icons: ['📚', '📕', '📗', '📘', '📙', '📔', '📒', '📓', '📃', '📜', '📰', '🔖', '🖊️', '✏️', '🖋️', '📝', '📑', '🎓', '🧠', '🔤', '🔠', '🔡', '🔢', '🧮', '📐', '📏', '🖍️', '🧩', '🔬', '🧪', '📋', '📄', '🗒️', '💬', '🗣️', '👂', '👀', '🧑‍🏫', '🏫', '🏛️', '💡', '🎯', '🧵', '🔠', '🅰️', '🅱️', '🆎', '🔡', '🈶'] },
  { label: '功能工具', icons: ['🔎', '🔕', '🛠️', '🔧', '🔨', '🧰', '📌', '📍', '🗑️', '🧹', '🔒', '🔓', '🔑', '🔗', '📎', '🖇️', '💾', '📁', '📂', '📤', '📥', '📩', '📨', '📬', '📮', '🖨️', '📷', '🖼️', '🎙️', '🎧', '🔊', '🔋', '🪛', '🪚', '🪜', '🧲', '🧯', '🪠', '🪣', '🧽', '🪥', '🪒', '🧴', '🪄', '🔦', '🕯️', '⏰', '⌛', '⏳', '📱', '☎️', '📞', '💻', '🖥️', '⌨️', '🖱️', '🕹️', '💿', '📀', '🧾', '💳', '💰', '🪙', '🏷️', '🛒', '📦', '📫', '📪', '🗃️', '🗄️', '🗂️'] },
  { label: '自然天气', icons: ['☀️', '🌤️', '⛅', '🌥️', '☁️', '🌧️', '⛈️', '🌩️', '❄️', '☃️', '🌈', '🌙', '🌟', '🌊', '💧', '🔥', '🌱', '🌿', '🍀', '🌳', '🌲', '🌴', '🌵', '🌷', '🌸', '🌼', '🌻', '🌺', '🍁', '🍂', '🌾', '🌍', '🌎', '🌏', '🌋', '🏔️', '⛰️', '🗻', '🏕️', '🏖️', '🏜️', '🏝️', '🌬️', '🌪️', '🌫️', '🌡️', '☔', '☂️', '🌂', '🪴', '🪻', '🪷', '🪹', '🪺', '🪸', '🪨', '🌰', '🍄', '🪵', '🌳', '🌴', '🌵', '🌼', '🪴'] },
  { label: '场景地点', icons: ['🏠', '🏡', '🏘️', '🏚️', '🏢', '🏬', '🏭', '🏦', '🏨', '🏩', '🏪', '🏫', '🏥', '🏦', '🏛️', '⛪', '🕌', '🕍', '🛕', '⛩️', '🗼', '🏰', '🏯', '🗽', '⛲', '⛺', '🏕️', '🏖️', '🏝️', '🏜️', '🏞️', '🌆', '🌇', '🌃', '🌉', '🌁', '🌄', '🌅', '🌌', '🛣️', '🛤️', '🌋', '🏔️', '⛰️', '🗻', '🌳', '🌲', '🌴', '🌾', '🌻', '🌷', '🌊', '🏞️', '🛝', '🎡', '🎢', '🎠', '🏟️', '🚉', '🚏', '🛫', '🛬', '⚓', '⛵', '🚢', '🚂', '🚇', '🚦', '🚥', '🚧', '🛑', '🌉', '🌁', '🏘️', '🏙️', '🛖', '🛕', '⛺', '🪟', '🚪', '🛋️', '🛏️', '🛁', '🚿', '🍽️'] },
  { label: '动物伙伴', icons: ['🐶', '🐱', '🐭', '🐹', '🐰', '🦊', '🐻', '🐼', '🐨', '🐯', '🦁', '🐮', '🐷', '🐸', '🐵', '🐔', '🐧', '🐦', '🦆', '🦉', '🦋', '🐢', '🐬', '🐳', '🦕', '🦖', '🐞', '🐝', '🐛', '🐺', '🐗', '🐴', '🦄', '🫎', '🫏', '🐑', '🐐', '🐪', '🐫', '🦒', '🦬', '🐘', '🦣', '🦏', '🦛', '🐀', '🐿️', '🦔', '🦇', '🐻‍❄️', '🐍', '🦎', '🐊', '🦭', '🦈', '🐟', '🐠', '🐡', '🦀', '🦞', '🦐', '🦑', '🐙', '🪼', '🦜', '🦚', '🦩', '🦢', '🪿', '🪶', '🕊️', '🦅', '🦃', '🪲', '🦗', '🪳', '🕷️', '🦂', '🐌', '🪱', '🦠'] },
  { label: '表情活动', icons: ['😀', '😃', '😄', '😁', '😆', '😊', '🙂', '😍', '🥰', '😘', '😎', '🤗', '🤔', '🥳', '😭', '😂', '😴', '🤩', '🙏', '👏', '👍', '👎', '👌', '✌️', '🤝', '💪', '🏃‍♂️', '🧘‍♀️', '🎉', '🎈', '🎁', '🎂', '🏅', '🏆', '⚽', '🏀', '🎨', '🎵', '🎮', '😇', '🥹', '😌', '😋', '😜', '🤓', '🧐', '😮', '😱', '🥺', '😡', '🤒', '🤧', '🤠', '🤖', '👻', '💀', '👽', '🤡', '💩', '🫶', '🤟', '🤘', '👋', '🤚', '✋', '🖐️', '🫱', '🫲', '🫳', '🫴', '🫰', '🤌', '🤏', '👐', '🙌', '🫂', '🦾', '🦿', '🧑‍🎨', '🧑‍🚀', '🧑‍🍳', '🧑‍🔬', '🚶', '🏃', '🕺', '💃', '🧗', '🏊', '🚴', '🎭', '🎤', '🎧', '🎹', '🥁', '🎻', '🎺', '🎷', '🪇', '🎬', '🎟️', '🎫', '🎪', '🎠', '🎡', '🎢', '🎳', '🎯', '🎱', '🪀', '🪁', '🎲', '🧸', '🪅', '🪩'] },
  { label: '生活物品', icons: ['🍎', '🍐', '🍊', '🍋', '🍇', '🍓', '🍉', '🍌', '🍍', '🥑', '🥕', '🌽', '🍞', '🍰', '🍪', '☕', '🥛', '🚗', '🚕', '🚌', '🚲', '🚂', '✈️', '🚀', '⛵', '🏫', '🛏️', '💡', '🧸', '🪁', '🍒', '🍑', '🥭', '🍈', '🫐', '🥝', '🥥', '🍅', '🥒', '🥬', '🥦', '🧄', '🧅', '🥔', '🍠', '🫘', '🥜', '🍄', '🫒', '🧀', '🥚', '🍳', '🥞', '🧇', '🥓', '🍗', '🍖', '🌭', '🍔', '🍟', '🍕', '🥪', '🌮', '🌯', '🫔', '🥗', '🍿', '🧈', '🧂', '🥫', '🍱', '🍘', '🍙', '🍚', '🍛', '🍜', '🍝', '🍣', '🍤', '🥟', '🍦', '🍨', '🍧', '🧁', '🍩', '🍫', '🍬', '🍭', '🧃', '🥤', '🧋', '🍵', '🍶', '🍺', '🛴', '🚙', '🚐', '🚎', '🏎️', '🚓', '🚑', '🚒', '🚚', '🚜', '🛵', '🏍️', '🚄', '🚅', '🚆', '🚇', '🚉', '🚁', '🛸', '🛶', '🚤', '🛳️', '⛴️', '🗽', '🗼', '🏰', '🏯', '🏟️', '🛝', '🛋️', '🚪', '🪟', '🪑', '🚿', '🛁', '🧻', '🪞', '🪴', '🧺', '🧦', '👒', '🎩', '👓', '🕶️', '👜', '👛', '🎒', '👟', '👗', '🧥', '🧤', '🧣', '💍', '⌚', '🪙', '🕰️'] },
]
export function IconPicker({ value, onChange, disabled, title, inline = false }: { value: string; onChange: (value: string) => void; disabled: boolean; title: string; inline?: boolean }) {
  const [open, setOpen] = useState(false)
  const [activeGroup, setActiveGroup] = useState(iconGroups[0].label)
  const pickerRef = useRef<HTMLDivElement>(null)
  const selectedGroup = iconGroups.find(group => group.label === activeGroup) || iconGroups[0]
  function openPicker() {
    if (!open) {
      const activeMatch = iconGroups.find(group => group.label === activeGroup && group.icons.includes(value))
      const matchingGroup = activeMatch || iconGroups.find(group => group.icons.includes(value))
      if (matchingGroup) setActiveGroup(matchingGroup.label)
    }
    setOpen(current => !current)
  }
  useEffect(() => {
    if (!open) return
    function closeOnOutsideClick(event: PointerEvent) {
      if (event.target instanceof Node && !pickerRef.current?.contains(event.target)) setOpen(false)
    }
    function closeOnEscape(event: KeyboardEvent) {
      if (event.key === 'Escape') setOpen(false)
    }
    document.addEventListener('pointerdown', closeOnOutsideClick)
    document.addEventListener('keydown', closeOnEscape)
    return () => {
      document.removeEventListener('pointerdown', closeOnOutsideClick)
      document.removeEventListener('keydown', closeOnEscape)
    }
  }, [open])
  return <div ref={pickerRef} className={`config-icon-picker ${inline ? 'inline' : ''} ${open ? 'open' : ''}`}>
    <span>图标</span>
    <button type="button" className="config-icon-trigger" aria-label={`选择${title}图标`} aria-expanded={open} disabled={disabled} onClick={openPicker}>
      <span>{value || '选择'}</span><ChevronDown size={13}/>
    </button>
    {open && <div className={`config-icon-popover ${inline ? 'config-icon-popover-inline' : ''}`}>
      <div className="config-icon-tabs" role="tablist" aria-label="图标分类">{iconGroups.map(group => <button type="button" key={group.label} role="tab" aria-selected={activeGroup === group.label} className={activeGroup === group.label ? 'active' : ''} onClick={() => setActiveGroup(group.label)}>{group.label}</button>)}</div>
      <div className="config-icon-options" role="tabpanel" aria-label={`${selectedGroup.label}图标`}><div className="config-icon-grid" role="listbox" aria-label="可选图标">{selectedGroup.icons.map(icon => <button type="button" key={icon} role="option" aria-selected={value === icon} title={icon} onClick={() => { onChange(icon); setOpen(false) }}>{icon}</button>)}</div></div>
      <label>自定义图标<input value={value} maxLength={16} disabled={disabled} onChange={event => onChange(event.target.value)} placeholder="输入 emoji 或符号"/></label>
    </div>}
  </div>
}


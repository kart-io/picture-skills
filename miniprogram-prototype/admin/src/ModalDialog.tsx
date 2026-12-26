import { useEffect, useId, useRef, type ReactNode } from 'react'
import { X } from 'lucide-react'

export function ModalDialog({ eyebrow, title, onClose, closeDisabled = false, className = '', children }: {
  eyebrow: string
  title: string
  onClose: () => void
  closeDisabled?: boolean
  className?: string
  children: ReactNode
}) {
  const dialogRef = useRef<HTMLElement>(null)
  const titleId = useId()
  const closeRef = useRef(onClose)
  const disabledRef = useRef(closeDisabled)

  useEffect(() => {
    closeRef.current = onClose
    disabledRef.current = closeDisabled
  }, [closeDisabled, onClose])

  useEffect(() => {
    const dialog = dialogRef.current
    const previousFocus = document.activeElement instanceof HTMLElement ? document.activeElement : null
    const previousOverflow = document.body.style.overflow
    document.body.style.overflow = 'hidden'
    const firstField = dialog?.querySelector<HTMLElement>('[autofocus]')
      || dialog?.querySelector<HTMLElement>('input:not(:disabled), textarea:not(:disabled), select:not(:disabled)')
      || dialog?.querySelector<HTMLElement>('button:not(:disabled)')
    ;(firstField || dialog)?.focus()

    function onKeyDown(event: KeyboardEvent) {
      if (event.key === 'Escape' && !disabledRef.current) {
        event.preventDefault()
        closeRef.current()
        return
      }
      if (event.key !== 'Tab' || !dialog) return
      const elements = [...dialog.querySelectorAll<HTMLElement>('a[href], button:not(:disabled), input:not(:disabled), select:not(:disabled), textarea:not(:disabled), [tabindex]:not([tabindex="-1"])')]
        .filter(element => element.offsetParent !== null)
      if (!elements.length) { event.preventDefault(); dialog.focus(); return }
      const first = elements[0]
      const last = elements[elements.length - 1]
      if (event.shiftKey && (document.activeElement === first || document.activeElement === dialog)) {
        event.preventDefault(); last.focus()
      } else if (!event.shiftKey && document.activeElement === last) {
        event.preventDefault(); first.focus()
      }
    }
    document.addEventListener('keydown', onKeyDown)
    return () => {
      document.body.style.overflow = previousOverflow
      document.removeEventListener('keydown', onKeyDown)
      previousFocus?.focus()
    }
  }, [])

  return <div className="modal-backdrop" onMouseDown={event => { if (event.target === event.currentTarget && !closeDisabled) onClose() }}>
    <section ref={dialogRef} className={`modal ${className}`} role="dialog" aria-modal="true" aria-labelledby={titleId} tabIndex={-1}>
      <header className="modal-header"><div><span className="eyebrow">{eyebrow}</span><h2 id={titleId}>{title}</h2></div><button type="button" className="modal-close" aria-label="关闭弹窗" disabled={closeDisabled} onClick={onClose}><X size={19}/></button></header>
      <div className="modal-content">{children}</div>
    </section>
  </div>
}

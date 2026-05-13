import { X } from 'lucide-react'
import { useEffect, type ReactNode } from 'react'

interface DrawerProps {
  open: boolean
  onClose: () => void
  title: string
  children: ReactNode
}

export default function Drawer({ open, onClose, title, children }: DrawerProps) {
  useEffect(() => {
    if (open) document.body.style.overflow = 'hidden'
    else document.body.style.overflow = ''
    return () => { document.body.style.overflow = '' }
  }, [open])

  return (
    <>
      {open && <div className="fixed inset-0 bg-black/50 backdrop-blur-sm z-40" onClick={onClose} />}
      <div
        className={`fixed top-0 right-0 h-full w-full max-w-lg bg-deep-800 border-l border-deep-700 z-50 transform transition-transform duration-300 ${
          open ? 'translate-x-0' : 'translate-x-full'
        }`}
      >
        <div className="flex items-center justify-between px-6 py-4 border-b border-deep-700">
          <h3 className="text-lg font-heading font-semibold text-deep-100">{title}</h3>
          <button onClick={onClose} className="p-1 rounded-lg hover:bg-deep-700 text-deep-400 hover:text-deep-100 transition-colors">
            <X size={18} />
          </button>
        </div>
        <div className="p-6 overflow-y-auto h-[calc(100%-65px)]">{children}</div>
      </div>
    </>
  )
}

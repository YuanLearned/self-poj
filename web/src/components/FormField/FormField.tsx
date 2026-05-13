import type { ReactNode } from 'react'

interface FormFieldProps {
  label: string
  children: ReactNode
  required?: boolean
  error?: string
}

export default function FormField({ label, children, required, error }: FormFieldProps) {
  return (
    <div className="mb-4">
      <label className="block text-sm font-medium text-deep-200 mb-1.5">
        {label}
        {required && <span className="text-rose-400 ml-1">*</span>}
      </label>
      {children}
      {error && <p className="mt-1 text-xs text-rose-400">{error}</p>}
    </div>
  )
}

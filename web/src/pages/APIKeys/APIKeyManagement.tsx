import { useEffect, useState, useCallback } from 'react'
import { Table } from '../../components/ui/table'
import { Sheet } from '../../components/ui/sheet'
import { Label } from '../../components/ui/label'
import { fetchAPIKeys, createAPIKey, updateAPIKey, deleteAPIKey } from '../../api/apikeys'
import type { APIKey, PaginatedData } from '../../types'

export default function APIKeyManagement() {
  const [data, setData] = useState<PaginatedData<APIKey> | null>(null)
  const [drawerOpen, setDrawerOpen] = useState(false)
  const [editing, setEditing] = useState<APIKey | null>(null)
  const [form, setForm] = useState({ name: '', provider: '', api_key: '', base_url: '' })

  const load = useCallback(async () => {
    try { setData((await fetchAPIKeys()).data) } catch { }
  }, [])

  useEffect(() => { load() }, [load])

  const openCreate = () => {
    setEditing(null)
    setForm({ name: '', provider: '', api_key: '', base_url: '' })
    setDrawerOpen(true)
  }

  const openEdit = (key: APIKey) => {
    setEditing(key)
    setForm({ name: key.name, provider: key.provider, api_key: key.api_key, base_url: key.base_url })
    setDrawerOpen(true)
  }

  const handleSave = async () => {
    if (editing) await updateAPIKey(editing.id, form)
    else await createAPIKey(form)
    setDrawerOpen(false)
    load()
  }

  const handleDelete = async (id: string) => {
    if (!confirm('确定删除此密钥？')) return
    await deleteAPIKey(id)
    load()
  }

  return (
    <div className="animate-fade-in">
      <div className="flex items-center justify-between mb-6">
        <h1 className="text-2xl font-heading font-bold text-deep-100">API 密钥管理</h1>
        <button onClick={openCreate} className="px-4 py-2 bg-indigo-600 hover:bg-indigo-500 text-white text-sm font-medium rounded-lg transition-colors">新建密钥</button>
      </div>
      <Table
        columns={[
          { key: 'name', header: '名称' },
          { key: 'provider', header: '提供商' },
          { key: 'api_key', header: '密钥', render: (item) => <span className="text-deep-400 font-mono">••••{String(item.api_key).slice(-4)}</span> },
          { key: 'base_url', header: 'Base URL' },
          {
            key: 'actions', header: '操作', width: '120px',
            render: (item) => (
              <div className="flex items-center gap-2">
                <button onClick={(e) => { e.stopPropagation(); openEdit(item as unknown as APIKey) }} className="text-xs text-indigo-400 hover:text-indigo-300">编辑</button>
                <button onClick={(e) => { e.stopPropagation(); handleDelete(item.id as string) }} className="text-xs text-rose-400 hover:text-rose-300">删除</button>
              </div>
            ),
          },
        ]}
        data={data?.items || []}
        keyExtractor={(item) => item.id}
        searchable
        searchKeys={['name', 'provider']}
      />
      <Sheet open={drawerOpen} onClose={() => setDrawerOpen(false)} title={editing ? '编辑密钥' : '新建密钥'}>
        <div className="space-y-4">
          <div>
            <Label htmlFor="key-name">名称 <span className="text-rose-400">*</span></Label>
            <input id="key-name" value={form.name} onChange={(e) => setForm({ ...form, name: e.target.value })} className="w-full px-3 py-2 bg-deep-900 border border-deep-600 rounded-lg text-sm text-deep-100 focus:outline-none focus:border-indigo-500/50" />
          </div>
          <div>
            <Label htmlFor="key-provider">提供商 <span className="text-rose-400">*</span></Label>
            <input id="key-provider" value={form.provider} onChange={(e) => setForm({ ...form, provider: e.target.value })} className="w-full px-3 py-2 bg-deep-900 border border-deep-600 rounded-lg text-sm text-deep-100 focus:outline-none focus:border-indigo-500/50" />
          </div>
          <div>
            <Label htmlFor="key-value">API 密钥 <span className="text-rose-400">*</span></Label>
            <input id="key-value" value={form.api_key} onChange={(e) => setForm({ ...form, api_key: e.target.value })} className="w-full px-3 py-2 bg-deep-900 border border-deep-600 rounded-lg text-sm text-deep-100 focus:outline-none focus:border-indigo-500/50" />
          </div>
          <div>
            <Label htmlFor="key-base-url">Base URL</Label>
            <input id="key-base-url" value={form.base_url} onChange={(e) => setForm({ ...form, base_url: e.target.value })} className="w-full px-3 py-2 bg-deep-900 border border-deep-600 rounded-lg text-sm text-deep-100 focus:outline-none focus:border-indigo-500/50" />
          </div>
        </div>
        <div className="flex justify-end gap-3 mt-6">
          <button onClick={() => setDrawerOpen(false)} className="px-4 py-2 text-sm text-deep-300 hover:text-deep-100 transition-colors">取消</button>
          <button onClick={handleSave} className="px-4 py-2 bg-indigo-600 hover:bg-indigo-500 text-white text-sm font-medium rounded-lg transition-colors">保存</button>
        </div>
      </Sheet>
    </div>
  )
}

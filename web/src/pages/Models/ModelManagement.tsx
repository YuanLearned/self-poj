import { useEffect, useState, useCallback } from 'react'
import { Table } from '../../components/ui/table'
import { Sheet } from '../../components/ui/sheet'
import { Label } from '../../components/ui/label'
import { fetchModels, createModel, updateModel, deleteModel } from '../../api/models'
import type { AIModel, PaginatedData } from '../../types'

export default function ModelManagement() {
  const [data, setData] = useState<PaginatedData<AIModel> | null>(null)
  const [drawerOpen, setDrawerOpen] = useState(false)
  const [editing, setEditing] = useState<AIModel | null>(null)
  const [form, setForm] = useState({ name: '', provider: '', price_input: 0, price_output: 0 })

  const load = useCallback(async () => {
    try { setData((await fetchModels()).data) } catch { }
  }, [])

  useEffect(() => { load() }, [load])

  const openCreate = () => {
    setEditing(null)
    setForm({ name: '', provider: '', price_input: 0, price_output: 0 })
    setDrawerOpen(true)
  }

  const openEdit = (model: AIModel) => {
    setEditing(model)
    setForm({ name: model.name, provider: model.provider, price_input: model.price_input, price_output: model.price_output })
    setDrawerOpen(true)
  }

  const handleSave = async () => {
    if (editing) await updateModel(editing.id, form)
    else await createModel(form)
    setDrawerOpen(false)
    load()
  }

  const handleDelete = async (id: string) => {
    if (!confirm('确定删除此模型？')) return
    await deleteModel(id)
    load()
  }

  return (
    <div className="animate-fade-in">
      <div className="flex items-center justify-between mb-6">
        <h1 className="text-2xl font-heading font-bold text-deep-100">模型管理</h1>
        <button onClick={openCreate} className="px-4 py-2 bg-indigo-600 hover:bg-indigo-500 text-white text-sm font-medium rounded-lg transition-colors">新建模型</button>
      </div>
      <Table
        columns={[
          { key: 'name', header: '名称' },
          { key: 'provider', header: '提供商' },
          { key: 'price_input', header: '输入价格' },
          { key: 'price_output', header: '输出价格' },
          {
            key: 'actions', header: '操作', width: '120px',
            render: (item) => (
              <div className="flex items-center gap-2">
                <button onClick={(e) => { e.stopPropagation(); openEdit(item as unknown as AIModel) }} className="text-xs text-indigo-400 hover:text-indigo-300">编辑</button>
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
      <Sheet open={drawerOpen} onClose={() => setDrawerOpen(false)} title={editing ? '编辑模型' : '新建模型'}>
        <div className="space-y-4">
          <div>
            <Label htmlFor="model-name">模型名称 <span className="text-rose-400">*</span></Label>
            <input id="model-name" value={form.name} onChange={(e) => setForm({ ...form, name: e.target.value })} className="w-full px-3 py-2 bg-deep-900 border border-deep-600 rounded-lg text-sm text-deep-100 focus:outline-none focus:border-indigo-500/50" />
          </div>
          <div>
            <Label htmlFor="model-provider">提供商 <span className="text-rose-400">*</span></Label>
            <input id="model-provider" value={form.provider} onChange={(e) => setForm({ ...form, provider: e.target.value })} className="w-full px-3 py-2 bg-deep-900 border border-deep-600 rounded-lg text-sm text-deep-100 focus:outline-none focus:border-indigo-500/50" />
          </div>
          <div>
            <Label htmlFor="model-price-input">输入价格 <span className="text-rose-400">*</span></Label>
            <input id="model-price-input" type="number" value={form.price_input} onChange={(e) => setForm({ ...form, price_input: Number(e.target.value) })} className="w-full px-3 py-2 bg-deep-900 border border-deep-600 rounded-lg text-sm text-deep-100 focus:outline-none focus:border-indigo-500/50" />
          </div>
          <div>
            <Label htmlFor="model-price-output">输出价格 <span className="text-rose-400">*</span></Label>
            <input id="model-price-output" type="number" value={form.price_output} onChange={(e) => setForm({ ...form, price_output: Number(e.target.value) })} className="w-full px-3 py-2 bg-deep-900 border border-deep-600 rounded-lg text-sm text-deep-100 focus:outline-none focus:border-indigo-500/50" />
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

import { useEffect, useState, useCallback } from 'react'
import { Table } from '../../components/ui/table'
import { Sheet } from '../../components/ui/sheet'
import { Label } from '../../components/ui/label'
import { fetchProducts, createProduct, updateProduct, deleteProduct } from '../../api/products'
import type { Product, PaginatedData } from '../../types'

export default function ProductManagement() {
  const [data, setData] = useState<PaginatedData<Product> | null>(null)
  const [drawerOpen, setDrawerOpen] = useState(false)
  const [editing, setEditing] = useState<Product | null>(null)
  const [form, setForm] = useState({ name: '', description: '', price: 0 })

  const load = useCallback(async () => {
    try { setData((await fetchProducts()).data) } catch { }
  }, [])

  useEffect(() => { load() }, [load])

  const openCreate = () => {
    setEditing(null)
    setForm({ name: '', description: '', price: 0 })
    setDrawerOpen(true)
  }

  const openEdit = (product: Product) => {
    setEditing(product)
    setForm({ name: product.name, description: product.description || '', price: product.price })
    setDrawerOpen(true)
  }

  const handleSave = async () => {
    if (editing) await updateProduct(editing.id, form)
    else await createProduct(form)
    setDrawerOpen(false)
    load()
  }

  const handleDelete = async (id: string) => {
    if (!confirm('确定删除此产品？')) return
    await deleteProduct(id)
    load()
  }

  return (
    <div className="animate-fade-in">
      <div className="flex items-center justify-between mb-6">
        <h1 className="text-2xl font-heading font-bold text-deep-100">产品管理</h1>
        <button onClick={openCreate} className="px-4 py-2 bg-indigo-600 hover:bg-indigo-500 text-white text-sm font-medium rounded-lg transition-colors">新建产品</button>
      </div>
      <Table
        columns={[
          { key: 'name', header: '名称' },
          { key: 'description', header: '描述' },
          { key: 'price', header: '价格' },
          {
            key: 'actions', header: '操作', width: '120px',
            render: (item) => (
              <div className="flex items-center gap-2">
                <button onClick={(e) => { e.stopPropagation(); openEdit(item as unknown as Product) }} className="text-xs text-indigo-400 hover:text-indigo-300">编辑</button>
                <button onClick={(e) => { e.stopPropagation(); handleDelete(item.id as string) }} className="text-xs text-rose-400 hover:text-rose-300">删除</button>
              </div>
            ),
          },
        ]}
        data={data?.items || []}
        keyExtractor={(item) => item.id}
        searchable
        searchKeys={['name', 'description']}
      />
      <Sheet open={drawerOpen} onClose={() => setDrawerOpen(false)} title={editing ? '编辑产品' : '新建产品'}>
        <div className="space-y-4">
          <div>
            <Label htmlFor="product-name">名称 <span className="text-rose-400">*</span></Label>
            <input id="product-name" value={form.name} onChange={(e) => setForm({ ...form, name: e.target.value })} className="w-full px-3 py-2 bg-deep-900 border border-deep-600 rounded-lg text-sm text-deep-100 focus:outline-none focus:border-indigo-500/50" />
          </div>
          <div>
            <Label htmlFor="product-desc">描述</Label>
            <textarea id="product-desc" value={form.description} onChange={(e) => setForm({ ...form, description: e.target.value })} className="w-full px-3 py-2 bg-deep-900 border border-deep-600 rounded-lg text-sm text-deep-100 focus:outline-none focus:border-indigo-500/50 min-h-[80px] resize-y" />
          </div>
          <div>
            <Label htmlFor="product-price">价格 <span className="text-rose-400">*</span></Label>
            <input id="product-price" type="number" value={form.price} onChange={(e) => setForm({ ...form, price: Number(e.target.value) })} className="w-full px-3 py-2 bg-deep-900 border border-deep-600 rounded-lg text-sm text-deep-100 focus:outline-none focus:border-indigo-500/50" />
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

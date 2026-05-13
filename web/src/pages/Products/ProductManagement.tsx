import { useEffect, useState, useCallback } from 'react'
import DataTable from '../../components/DataTable/DataTable'
import Drawer from '../../components/Drawer/Drawer'
import FormField from '../../components/FormField/FormField'
import { fetchProducts, createProduct, updateProduct, deleteProduct } from '../../api/products'
import type { Product, PaginatedData } from '../../types'

export default function ProductManagement() {
  const [data, setData] = useState<PaginatedData<Product> | null>(null)
  const [drawerOpen, setDrawerOpen] = useState(false)
  const [editing, setEditing] = useState<Product | null>(null)
  const [form, setForm] = useState({ name: '', description: '', price: 0, stock: 0 })

  const load = useCallback(async () => {
    try { setData((await fetchProducts()).data) } catch { }
  }, [])

  useEffect(() => { load() }, [load])

  const openCreate = () => {
    setEditing(null)
    setForm({ name: '', description: '', price: 0, stock: 0 })
    setDrawerOpen(true)
  }

  const openEdit = (product: Product) => {
    setEditing(product)
    setForm({ name: product.name, description: product.description, price: product.price, stock: product.stock })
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
      <DataTable
        columns={[
          { key: 'name', header: '名称' },
          { key: 'description', header: '描述' },
          { key: 'price', header: '价格' },
          { key: 'stock', header: '库存' },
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
        searchKeys={['name']}
      />
      <Drawer open={drawerOpen} onClose={() => setDrawerOpen(false)} title={editing ? '编辑产品' : '新建产品'}>
        <FormField label="名称" required>
          <input value={form.name} onChange={(e) => setForm({ ...form, name: e.target.value })} className="w-full px-3 py-2 bg-deep-900 border border-deep-600 rounded-lg text-sm text-deep-100 focus:outline-none focus:border-indigo-500/50" />
        </FormField>
        <FormField label="描述">
          <textarea value={form.description} onChange={(e) => setForm({ ...form, description: e.target.value })} rows={3} className="w-full px-3 py-2 bg-deep-900 border border-deep-600 rounded-lg text-sm text-deep-100 focus:outline-none focus:border-indigo-500/50 resize-none" />
        </FormField>
        <FormField label="价格" required>
          <input type="number" step="0.01" value={form.price} onChange={(e) => setForm({ ...form, price: Number(e.target.value) })} className="w-full px-3 py-2 bg-deep-900 border border-deep-600 rounded-lg text-sm text-deep-100 focus:outline-none focus:border-indigo-500/50" />
        </FormField>
        <FormField label="库存" required>
          <input type="number" value={form.stock} onChange={(e) => setForm({ ...form, stock: Number(e.target.value) })} className="w-full px-3 py-2 bg-deep-900 border border-deep-600 rounded-lg text-sm text-deep-100 focus:outline-none focus:border-indigo-500/50" />
        </FormField>
        <div className="flex justify-end gap-3 mt-6">
          <button onClick={() => setDrawerOpen(false)} className="px-4 py-2 text-sm text-deep-300 hover:text-deep-100 transition-colors">取消</button>
          <button onClick={handleSave} className="px-4 py-2 bg-indigo-600 hover:bg-indigo-500 text-white text-sm font-medium rounded-lg transition-colors">保存</button>
        </div>
      </Drawer>
    </div>
  )
}

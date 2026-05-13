import { useEffect, useState, useCallback } from 'react'
import { Table } from '../../components/ui/table'
import { Sheet } from '../../components/ui/sheet'
import { Label } from '../../components/ui/label'
import { fetchUsers, createUser, updateUser, deleteUser } from '../../api/users'
import type { User, PaginatedData } from '../../types'

export default function UserManagement() {
  const [data, setData] = useState<PaginatedData<User> | null>(null)
  const [drawerOpen, setDrawerOpen] = useState(false)
  const [editing, setEditing] = useState<User | null>(null)
  const [form, setForm] = useState({ name: '', email: '', age: 0 })

  const load = useCallback(async () => {
    try { setData((await fetchUsers()).data) } catch { }
  }, [])

  useEffect(() => { load() }, [load])

  const openCreate = () => {
    setEditing(null)
    setForm({ name: '', email: '', age: 0 })
    setDrawerOpen(true)
  }

  const openEdit = (user: User) => {
    setEditing(user)
    setForm({ name: user.name, email: user.email, age: user.age || 0 })
    setDrawerOpen(true)
  }

  const handleSave = async () => {
    if (editing) await updateUser(editing.id, form)
    else await createUser(form)
    setDrawerOpen(false)
    load()
  }

  const handleDelete = async (id: string) => {
    if (!confirm('确定删除此用户？')) return
    await deleteUser(id)
    load()
  }

  return (
    <div className="animate-fade-in">
      <div className="flex items-center justify-between mb-6">
        <h1 className="text-2xl font-heading font-bold text-deep-100">用户管理</h1>
        <button onClick={openCreate} className="px-4 py-2 bg-indigo-600 hover:bg-indigo-500 text-white text-sm font-medium rounded-lg transition-colors">新建用户</button>
      </div>
      <Table
        columns={[
          { key: 'name', header: '名称' },
          { key: 'email', header: '邮箱' },
          { key: 'age', header: '年龄' },
          {
            key: 'created_at', header: '创建时间',
            render: (item) => new Date(item.created_at as string).toLocaleDateString('zh-CN'),
          },
          {
            key: 'actions', header: '操作', width: '120px',
            render: (item) => (
              <div className="flex items-center gap-2">
                <button onClick={(e) => { e.stopPropagation(); openEdit(item as unknown as User) }} className="text-xs text-indigo-400 hover:text-indigo-300">编辑</button>
                <button onClick={(e) => { e.stopPropagation(); handleDelete(item.id as string) }} className="text-xs text-rose-400 hover:text-rose-300">删除</button>
              </div>
            ),
          },
        ]}
        data={data?.items || []}
        keyExtractor={(item) => item.id}
        searchable
        searchKeys={['name', 'email']}
      />
      <Sheet open={drawerOpen} onClose={() => setDrawerOpen(false)} title={editing ? '编辑用户' : '新建用户'}>
        <div className="space-y-4">
          <div>
            <Label htmlFor="user-name">名称 <span className="text-rose-400">*</span></Label>
            <input id="user-name" value={form.name} onChange={(e) => setForm({ ...form, name: e.target.value })} className="w-full px-3 py-2 bg-deep-900 border border-deep-600 rounded-lg text-sm text-deep-100 focus:outline-none focus:border-indigo-500/50" />
          </div>
          <div>
            <Label htmlFor="user-email">邮箱 <span className="text-rose-400">*</span></Label>
            <input id="user-email" value={form.email} onChange={(e) => setForm({ ...form, email: e.target.value })} className="w-full px-3 py-2 bg-deep-900 border border-deep-600 rounded-lg text-sm text-deep-100 focus:outline-none focus:border-indigo-500/50" />
          </div>
          <div>
            <Label htmlFor="user-age">年龄</Label>
            <input id="user-age" type="number" value={form.age} onChange={(e) => setForm({ ...form, age: Number(e.target.value) })} className="w-full px-3 py-2 bg-deep-900 border border-deep-600 rounded-lg text-sm text-deep-100 focus:outline-none focus:border-indigo-500/50" />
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

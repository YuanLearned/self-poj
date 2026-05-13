import { ConfigProvider, theme } from 'antd'
import { Routes, Route } from 'react-router'
import Layout from './components/Layout/Layout'
import Dashboard from './pages/Dashboard/Dashboard'
import ConversationList from './pages/Conversations/ConversationList'
import ConversationChat from './pages/Conversations/ConversationChat'
import ModelManagement from './pages/Models/ModelManagement'
import APIKeyManagement from './pages/APIKeys/APIKeyManagement'
import UserManagement from './pages/Users/UserManagement'
import ProductManagement from './pages/Products/ProductManagement'
import LogViewer from './pages/Logs/LogViewer'

export default function App() {
  return (
    <ConfigProvider
      theme={{
        algorithm: theme.darkAlgorithm,
        token: {
          colorPrimary: '#6366f1',
          colorBgContainer: '#151925',
          colorBgElevated: '#1c2233',
          colorBorder: '#262e45',
          colorText: '#b0bcd5',
          colorTextSecondary: '#7c8db0',
          colorBgLayout: '#0a0c14',
          borderRadius: 8,
          fontFamily: "'Inter', system-ui, -apple-system, sans-serif",
        },
      }}
    >
      <Routes>
        <Route element={<Layout />}>
          <Route index element={<Dashboard />} />
          <Route path="conversations" element={<ConversationList />} />
          <Route path="conversations/:id" element={<ConversationChat />} />
          <Route path="models" element={<ModelManagement />} />
          <Route path="apikeys" element={<APIKeyManagement />} />
          <Route path="users" element={<UserManagement />} />
          <Route path="products" element={<ProductManagement />} />
          <Route path="logs" element={<LogViewer />} />
        </Route>
      </Routes>
    </ConfigProvider>
  )
}

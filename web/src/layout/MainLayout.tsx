import { Layout, Menu, Button, Avatar, Space, Typography } from 'antd'
import {
  DashboardOutlined,
  DatabaseOutlined,
  ExperimentOutlined,
  GiftOutlined,
  ScheduleOutlined,
  UploadOutlined,
  SettingOutlined,
  LogoutOutlined,
  UserOutlined,
} from '@ant-design/icons'
import { Outlet, useNavigate, useLocation } from 'react-router-dom'

const { Header, Sider, Content } = Layout

const menuItems = [
  { key: '/dashboard', icon: <DashboardOutlined />, label: '概览' },
  { key: '/inventory', icon: <DatabaseOutlined />, label: '库存管理' },
  { key: '/materials', icon: <ExperimentOutlined />, label: '原料管理' },
  { key: '/products', icon: <GiftOutlined />, label: '成品管理' },
  { key: '/recipes', icon: <ExperimentOutlined />, label: '配方管理' },
  { key: '/production', icon: <ScheduleOutlined />, label: '生产计划' },
  { key: '/import', icon: <UploadOutlined />, label: '数据导入' },
  { key: '/settings', icon: <SettingOutlined />, label: '系统配置' },
]

export default function MainLayout() {
  const navigate = useNavigate()
  const location = useLocation()
  const selected = '/' + (location.pathname.split('/')[1] || 'dashboard')

  const logout = () => {
    localStorage.removeItem('token')
    navigate('/login')
  }

  return (
    <Layout style={{ minHeight: '100vh' }}>
      <Sider theme="light" breakpoint="lg" collapsedWidth="0">
        <div style={{ height: 56, display: 'flex', alignItems: 'center', justifyContent: 'center', fontWeight: 700, color: '#d4863c' }}>
          小石面包店
        </div>
        <Menu mode="inline" selectedKeys={[selected]} items={menuItems} onClick={(e) => navigate(e.key)} />
      </Sider>
      <Layout>
        <Header className="app-header">
          <Typography.Title level={4} style={{ margin: 0 }}>
            面包店管理系统
          </Typography.Title>
          <Space>
            <Avatar icon={<UserOutlined />} />
            <Button type="text" icon={<LogoutOutlined />} onClick={logout}>
              退出
            </Button>
          </Space>
        </Header>
        <Content style={{ margin: 16, padding: 16, background: '#f5f5f5', borderRadius: 8 }}>
          <Outlet />
        </Content>
      </Layout>
    </Layout>
  )
}

import { useEffect, useState } from 'react'
import { Row, Col, Card, Statistic, Table, Tag, Alert, Typography } from 'antd'
import { dashboardApi } from '../api'
import type { AlertItem, ExpiryItem } from '../api'

export default function Dashboard() {
  const [data, setData] = useState<any>(null)
  const [loading, setLoading] = useState(false)

  const load = async () => {
    setLoading(true)
    try {
      setData(await dashboardApi.overview())
    } finally {
      setLoading(false)
    }
  }
  useEffect(() => {
    load()
  }, [])

  const safetyCols = [
    { title: '原料', dataIndex: 'materialName' },
    { title: '当前库存', dataIndex: 'currentQty' },
    { title: '安全库存', dataIndex: 'safetyStock' },
    { title: '缺口', dataIndex: 'gap', render: (v: number) => <Tag color="red">{v}</Tag> },
  ]
  const expiryCols = [
    { title: '批次', dataIndex: 'batchNo' },
    { title: '原料', dataIndex: 'materialName' },
    { title: '剩余', dataIndex: 'remaining' },
    { title: '过期日', dataIndex: 'expiryDate' },
    {
      title: '剩余天数',
      dataIndex: 'daysLeft',
      render: (v: number) => <Tag color={v < 0 ? 'red' : 'orange'}>{v} 天</Tag>,
    },
  ]

  return (
    <div>
      <Row gutter={16}>
        <Col span={6}>
          <Card className="stat-card">
            <Statistic title="原料种类" value={data?.materialTotal ?? 0} />
          </Card>
        </Col>
        <Col span={6}>
          <Card className="stat-card">
            <Statistic title="配方数量" value={data?.recipeTotal ?? 0} />
          </Card>
        </Col>
        <Col span={6}>
          <Card className="stat-card">
            <Statistic title="生产计划" value={data?.productionTotal ?? 0} />
          </Card>
        </Col>
        <Col span={6}>
          <Card className="stat-card">
            <Statistic title="安全库存预警" value={data?.safetyCount ?? 0} valueStyle={{ color: '#cf1322' }} />
          </Card>
        </Col>
      </Row>

      {data && data.safetyCount === 0 && data.expiryCount === 0 && (
        <Alert style={{ marginTop: 16 }} type="success" message="当前没有库存预警与保质期提醒，一切正常" />
      )}

      <Row gutter={16} style={{ marginTop: 16 }}>
        <Col span={12}>
          <Card title="安全库存预警" loading={loading}>
            <Table rowKey="materialId" size="small" pagination={false} dataSource={data?.safety ?? []} columns={safetyCols} />
          </Card>
        </Col>
        <Col span={12}>
          <Card title="保质期提醒（7天内）" loading={loading}>
            <Table rowKey="batchNo" size="small" pagination={false} dataSource={data?.expiry ?? []} columns={expiryCols} />
          </Card>
        </Col>
      </Row>
    </div>
  )
}

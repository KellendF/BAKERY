import { useState } from 'react'
import { Button, Upload, Card, Table, Select, Space, message, Alert, Typography, Divider } from 'antd'
import { UploadOutlined, DownloadOutlined } from '@ant-design/icons'
import { importApi } from '../api'
import type { ImportPreview, ImportResult } from '../api'

export default function DataImport() {
  const [file, setFile] = useState<File | null>(null)
  const [preview, setPreview] = useState<ImportPreview | null>(null)
  const [mapping, setMapping] = useState<Record<string, string>>({})
  const [result, setResult] = useState<ImportResult | null>(null)
  const [loading, setLoading] = useState(false)

  const onFile = (f: File) => {
    setFile(f)
    setPreview(null)
    setResult(null)
    return false // 阻止自动上传
  }

  const doPreview = async () => {
    if (!file) return message.warning('请先选择文件')
    setLoading(true)
    try {
      const p = await importApi.preview(file)
      setPreview(p)
      setMapping(p.suggested)
    } catch (e: any) {
      message.error(e?.response?.data?.message || '预览失败')
    } finally {
      setLoading(false)
    }
  }

  const doExecute = async () => {
    if (!file) return
    setLoading(true)
    try {
      const res = await importApi.execute(file, mapping)
      setResult(res)
      message.success(`导入完成：成功 ${res.imported} 行，跳过 ${res.skipped} 行`)
    } catch (e: any) {
      message.error(e?.response?.data?.message || '导入失败')
    } finally {
      setLoading(false)
    }
  }

  return (
    <div>
      <Card title="POS 数据导入">
        <Space wrap>
          <Button icon={<DownloadOutlined />} onClick={() => importApi.template()}>下载导入模板</Button>
          <Upload beforeUpload={onFile} showUploadList={false} accept=".csv,.xlsx,.xls">
            <Button icon={<UploadOutlined />}>选择文件 (CSV / Excel)</Button>
          </Upload>
          {file && <Typography.Text>已选择：{file.name}</Typography.Text>}
          <Button type="primary" onClick={doPreview} loading={loading}>预览并映射</Button>
        </Space>

        {preview && (
          <>
            <Alert style={{ margin: '16px 0' }} type="info"
              message={`检测到 ${preview.totalRows} 行数据，已自动建议字段映射，可手动调整后再导入。`} />
            <Divider orientation="left">字段映射</Divider>
            <Space direction="vertical" style={{ width: '100%' }}>
              {preview.targets.map((t) => (
                <Space key={t.key}>
                  <Typography.Text style={{ width: 90 }}>{t.label}</Typography.Text>
                  <Select
                    style={{ width: 240 }}
                    value={mapping[t.key]}
                    placeholder="选择对应列"
                    onChange={(v) => setMapping((m) => ({ ...m, [t.key]: v }))}
                    options={preview.columns.map((c) => ({ value: c.sourceHeader, label: c.sourceHeader }))}
                  />
                </Space>
              ))}
            </Space>

            <Divider orientation="left">数据预览（前 10 行）</Divider>
            <Table
              size="small"
              pagination={false}
              dataSource={preview.rows}
              scroll={{ x: 'max-content' }}
              columns={preview.columns.map((c) => ({ title: c.sourceHeader, dataIndex: c.sourceHeader }))}
            />
            <Button type="primary" style={{ marginTop: 16 }} loading={loading} onClick={doExecute}>
              确认导入
            </Button>
          </>
        )}

        {result && (
          <Alert
            style={{ marginTop: 16 }}
            type={result.skipped > 0 ? 'warning' : 'success'}
            message={`导入完成：成功 ${result.imported} 行，跳过 ${result.skipped} 行`}
            description={result.errors.slice(0, 5).map((e, i) => <div key={i}>{e}</div>)}
          />
        )}
      </Card>
    </div>
  )
}

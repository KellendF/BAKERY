import { useEffect, useState } from 'react'
import {
  Table, Button, Modal, Form, Input, Select, Switch, Space, Tag, message, Popconfirm, Card, TimePicker,
} from 'antd'
import {
  PlusOutlined, SendOutlined, DeleteOutlined, EditOutlined, NotificationOutlined, ClockCircleOutlined,
} from '@ant-design/icons'
import dayjs from 'dayjs'
import { notificationApi, systemApi } from '../api'
import type { NotificationConfig, NotifyResult, SystemSettings } from '../api'

const channelOptions = [
  { value: 'dingtalk', label: '钉钉群机器人' },
  { value: 'serverchan', label: '微信方糖 (Server酱)' },
]

function channelLabel(ch: string) {
  return ch === 'dingtalk' ? '钉钉' : ch === 'serverchan' ? '微信方糖' : ch
}

export default function Settings() {
  const [list, setList] = useState<NotificationConfig[]>([])
  const [loading, setLoading] = useState(false)
  const [modalOpen, setModalOpen] = useState(false)
  const [editing, setEditing] = useState<NotificationConfig | null>(null)
  const [submitting, setSubmitting] = useState(false)
  const [form] = Form.useForm()

  const [pushOpen, setPushOpen] = useState(false)
  const [pushResult, setPushResult] = useState<NotifyResult | null>(null)
  const [pushing, setPushing] = useState(false)

  // ---------- 自动预警推送配置 ----------
  const [scheduleForm] = Form.useForm()
  const [scheduleLoading, setScheduleLoading] = useState(false)
  const [scheduleSaving, setScheduleSaving] = useState(false)

  const load = async () => {
    setLoading(true)
    try {
      setList(await notificationApi.list())
    } catch (e: any) {
      message.error(e?.response?.data?.message || '加载失败')
    } finally {
      setLoading(false)
    }
  }

  const loadSchedule = async () => {
    setScheduleLoading(true)
    try {
      const s: SystemSettings = await systemApi.get()
      scheduleForm.setFieldsValue({
        autoPushEnabled: s.autoPushEnabled,
        autoPushTimes: (s.autoPushTimes || []).map((t) => dayjs(t, 'HH:mm')),
      })
    } catch (e: any) {
      message.error(e?.response?.data?.message || '加载自动推送设置失败')
    } finally {
      setScheduleLoading(false)
    }
  }

  useEffect(() => {
    load()
    loadSchedule()
  }, [])

  const openCreate = () => {
    setEditing(null)
    form.resetFields()
    form.setFieldsValue({ channel: 'dingtalk', enabled: true, notifySafetyStock: true, notifyExpiry: true })
    setModalOpen(true)
  }

  const openEdit = (cfg: NotificationConfig) => {
    setEditing(cfg)
    form.resetFields()
    form.setFieldsValue({
      channel: cfg.channel,
      name: cfg.name,
      webhook: cfg.webhook,
      enabled: cfg.enabled,
      notifySafetyStock: cfg.notifySafetyStock,
      notifyExpiry: cfg.notifyExpiry,
      atMobiles: cfg.atMobiles || [],
    })
    setModalOpen(true)
  }

  const submit = async () => {
    const values = await form.validateFields()
    setSubmitting(true)
    try {
      const payload: any = { ...values, atMobiles: values.atMobiles || [] }
      if (editing) {
        await notificationApi.update(editing.id, payload)
        message.success('已更新配置')
      } else {
        await notificationApi.create(payload)
        message.success('已新增配置')
      }
      setModalOpen(false)
      load()
    } catch (e: any) {
      message.error(e?.response?.data?.message || '保存失败')
    } finally {
      setSubmitting(false)
    }
  }

  const remove = async (id: number) => {
    try {
      await notificationApi.remove(id)
      message.success('已删除')
      load()
    } catch (e: any) {
      message.error(e?.response?.data?.message || '删除失败')
    }
  }

  const test = async (id: number) => {
    try {
      await notificationApi.test(id)
      message.success('测试消息已发送，请到对应群查看')
    } catch (e: any) {
      message.error(e?.response?.data?.message || '发送失败')
    }
  }

  const pushAlerts = async () => {
    setPushing(true)
    try {
      const res = await notificationApi.pushAlerts()
      setPushResult(res)
      setPushOpen(true)
    } catch (e: any) {
      message.error(e?.response?.data?.message || '推送失败')
    } finally {
      setPushing(false)
    }
  }

  const saveSchedule = async () => {
    const values = await scheduleForm.validateFields()
    const times: string[] = (values.autoPushTimes || [])
      .map((v: any) => (dayjs.isDayjs(v) ? v.format('HH:mm') : String(v)))
      .filter((t: string) => t && t !== 'Invalid Date')
    setScheduleSaving(true)
    try {
      await systemApi.update({ autoPushEnabled: !!values.autoPushEnabled, autoPushTimes: times })
      message.success('自动推送设置已保存，到点将自动发送预警')
    } catch (e: any) {
      message.error(e?.response?.data?.message || '保存失败')
    } finally {
      setScheduleSaving(false)
    }
  }

  const columns = [
    { title: '名称', dataIndex: 'name' },
    {
      title: '渠道',
      dataIndex: 'channel',
      render: (ch: string) => <Tag color={ch === 'dingtalk' ? 'blue' : 'green'}>{channelLabel(ch)}</Tag>,
    },
    {
      title: 'Webhook',
      dataIndex: 'webhook',
      render: (v: string) => <span style={{ color: '#888', fontSize: 12 }}>{v.length > 40 ? v.slice(0, 40) + '…' : v}</span>,
    },
    {
      title: '启用',
      dataIndex: 'enabled',
      render: (v: boolean) => <Tag color={v ? 'success' : 'default'}>{v ? '启用' : '停用'}</Tag>,
    },
    {
      title: '安全库存预警',
      dataIndex: 'notifySafetyStock',
      render: (v: boolean) => v ? <Tag color="red">推送</Tag> : <Tag>不推送</Tag>,
    },
    {
      title: '保质期提醒',
      dataIndex: 'notifyExpiry',
      render: (v: boolean) => v ? <Tag color="orange">推送</Tag> : <Tag>不推送</Tag>,
    },
    {
      title: '@成员',
      dataIndex: 'atMobiles',
      render: (v: string[]) =>
        v && v.length > 0 ? <Tag color="purple">@{v.length} 人</Tag> : <span style={{ color: '#bbb' }}>—</span>,
    },
    {
      title: '操作',
      render: (_: any, r: NotificationConfig) => (
        <Space>
          <Button size="small" icon={<EditOutlined />} onClick={() => openEdit(r)}>编辑</Button>
          <Button size="small" icon={<NotificationOutlined />} onClick={() => test(r.id)}>测试</Button>
          <Popconfirm title="确认删除该渠道？" onConfirm={() => remove(r.id)}>
            <Button size="small" danger icon={<DeleteOutlined />} />
          </Popconfirm>
        </Space>
      ),
    },
  ]

  return (
    <div>
      {/* 自动预警推送配置 */}
      <Card
        title={<span><ClockCircleOutlined /> 自动预警推送</span>}
        style={{ marginBottom: 16 }}
        loading={scheduleLoading}
        extra={
          <Button type="primary" onClick={saveSchedule} loading={scheduleSaving}>
            保存自动推送设置
          </Button>
        }
      >
        <Form form={scheduleForm} layout="vertical">
          <Form.Item name="autoPushEnabled" label="启用每日定时自动推送" valuePropName="checked">
            <Switch />
          </Form.Item>
          <Form.List name="autoPushTimes">
            {(fields, { add, remove: rm }) => (
              <>
                <div style={{ marginBottom: 8, color: '#666' }}>每日推送时间点（可设置多个，到点自动推送当前安全库存预警与保质期提醒）</div>
                {fields.map((field) => (
                  <Space key={field.key} style={{ display: 'flex', marginBottom: 8 }}>
                    <Form.Item
                      {...field}
                      rules={[{ required: true, message: '请选择时间' }]}
                      style={{ marginBottom: 0 }}
                    >
                      <TimePicker format="HH:mm" minuteStep={5} placeholder="选择时间" />
                    </Form.Item>
                    <Button danger icon={<DeleteOutlined />} onClick={() => rm(field.name)}>删除</Button>
                  </Space>
                ))}
                <Button type="dashed" onClick={() => add(dayjs('09:00', 'HH:mm'))} icon={<PlusOutlined />}>
                  添加推送时间
                </Button>
              </>
            )}
          </Form.List>
        </Form>
      </Card>

      <Space style={{ marginBottom: 12 }}>
        <Button type="primary" icon={<PlusOutlined />} onClick={openCreate}>新增通知渠道</Button>
        <Button type="primary" ghost icon={<SendOutlined />} loading={pushing} onClick={pushAlerts}>
          一键推送当前预警
        </Button>
      </Space>
      <Table rowKey="id" loading={loading} dataSource={list} columns={columns} pagination={false} />

      <Modal
        open={modalOpen}
        title={editing ? '编辑通知渠道' : '新增通知渠道'}
        onCancel={() => setModalOpen(false)}
        onOk={submit}
        confirmLoading={submitting}
        width={560}
      >
        <Form form={form} layout="vertical">
          <Form.Item name="channel" label="渠道类型" rules={[{ required: true }]}>
            <Select options={channelOptions} disabled={!!editing} />
          </Form.Item>
          <Form.Item name="name" label="配置名称" rules={[{ required: true, message: '请输入名称' }]}>
            <Input placeholder="如：门店管理群 / 采购群" />
          </Form.Item>
          <Form.Item name="webhook" label="Webhook 地址" rules={[{ required: true, message: '请输入地址' }]}>
            <Input placeholder="钉钉: https://oapi.dingtalk.com/robot/send?access_token=xxx ｜ 方糖: https://sctapi.ftqq.com/xxxx.send" />
          </Form.Item>
          <Form.Item
            noStyle
            shouldUpdate={(p, c) => p.channel !== c.channel}
          >
            {({ getFieldValue }) =>
              getFieldValue('channel') === 'dingtalk' ? (
                <>
                  <Form.Item name="secret" label="加签密钥（可选）" tooltip="钉钉机器人安全设置为「加签」时填写；自定义关键词/白名单可留空">
                    <Input.Password placeholder="钉钉「加签」密钥，留空等于不修改" />
                  </Form.Item>
                  <Form.Item
                    name="atMobiles"
                    label="推送时 @ 群成员（可选）"
                    tooltip="填写群里成员的手机号，推送消息会 @ 这些成员。仅钉钉渠道有效"
                    rules={[
                      {
                        validator: (_: any, value: string[]) => {
                          if (!value || value.length === 0) return Promise.resolve()
                          for (const m of value) {
                            if (!/^1[3-9]\d{9}$/.test(String(m).trim())) {
                              return Promise.reject(new Error(`手机号格式不正确：${m}`))
                            }
                          }
                          return Promise.resolve()
                        },
                      },
                    ]}
                  >
                    <Select
                      mode="tags"
                      placeholder="输入手机号后回车添加，可添加多个"
                      tokenSeparators={[',', ' ', '\n']}
                      open={false}
                      suffixIcon={null}
                      maxCount={20}
                      style={{ width: '100%' }}
                    />
                  </Form.Item>
                </>
              ) : null
            }
          </Form.Item>
          <Form.Item name="enabled" label="启用该渠道" valuePropName="checked">
            <Switch />
          </Form.Item>
          <Form.Item name="notifySafetyStock" label="推送安全库存预警" valuePropName="checked">
            <Switch />
          </Form.Item>
          <Form.Item name="notifyExpiry" label="推送保质期提醒" valuePropName="checked">
            <Switch />
          </Form.Item>
        </Form>
      </Modal>

      <Modal open={pushOpen} title="预警推送结果" onCancel={() => setPushOpen(false)} footer={null}>
        {pushResult && (
          <div>
            <p>
              成功 <b style={{ color: '#52c41a' }}>{pushResult.sent}</b> 个渠道，
              失败 <b style={{ color: '#cf1322' }}>{pushResult.failed}</b> 个；
              安全库存预警 {pushResult.safetyCount} 项，保质期提醒 {pushResult.expiryCount} 项。
            </p>
            <ul style={{ paddingLeft: 18 }}>
              {pushResult.details.map((d, i) => <li key={i} style={{ marginBottom: 4 }}>{d}</li>)}
            </ul>
          </div>
        )}
      </Modal>
    </div>
  )
}

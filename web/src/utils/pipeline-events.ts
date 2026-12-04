type EventOption = { value: string; label: string }
type EventGroup = { label: string; options: EventOption[] }
const pairs = (prefix: string, actions: Array<[string, string]>): EventOption[] =>
  actions.flatMap(([action, label]) => [
    { value: `${prefix}.${action}.before`, label: `${label}前` },
    { value: `${prefix}.${action}.after`, label: `${label}后` },
  ])
const crud: Array<[string, string]> = [['create', '创建'], ['update', '更新'], ['delete', '删除']]

export const pipelineTriggerGroups: EventGroup[] = [
  { label: '文章', options: pairs('article', [...crud, ['status', '状态／置顶变更']]) },
  { label: '专栏', options: pairs('column', [...crud, ['status', '发布状态变更'], ['directory', '目录调整']]) },
  { label: '评论', options: pairs('comment', [['create', '创建'], ['approval', '审批'], ['reply', '回复'], ['delete', '删除']]) },
  { label: '登录', options: [
    { value: 'login.before', label: '登录前' },
    { value: 'login.after', label: '登录成功' },
    { value: 'login.failed', label: '登录失败' },
  ] },
  { label: '分类', options: pairs('category', crud) },
  { label: '标签', options: pairs('tag', crud) },
  { label: '导航菜单', options: pairs('nav_menu', crud) },
  { label: '媒体', options: pairs('media', [['upload', '上传'], ['delete', '删除']]) },
  { label: '手动', options: [{ value: 'manual', label: '手动触发' }] },
]
const labels: Record<string, string> = Object.fromEntries(pipelineTriggerGroups.flatMap(group =>
  group.options.map(option => [option.value, group.label === '登录' || group.label === '手动' ? option.label : group.label + option.label]),
))
export const pipelineTriggerLabel = (trigger: string): string => labels[trigger] ?? trigger

export function pipelineEventHelp(trigger: string): string {
  if (trigger === 'login.failed') return '账号密码验证或登录服务失败后触发；包含 username、ip、user_agent、success 和 reason，不包含密码。参数格式错误和流水线拦截不触发。'
  if (!trigger.endsWith('.before')) return '操作成功后异步执行；可读取 event.data、查询数据或发送通知，修改 event.data 不会回写已保存内容。手动触发使用传入的参数。'
  if (/^(article|category|tag|nav_menu)\.(create|update)\.before$/.test(trigger)) return '可修改 event.data 中的业务字段，修改后仍需通过原有校验。密码、密钥不可读取或修改；调用 abort("原因") 可中止操作。'
  if (/^column\.(create|update)\.before$/.test(trigger)) return '可修改专栏名称、摘要、介绍、状态及置顶等元信息；文章 ID、目录和 revision 不可修改。更新事件提供 previous 快照，abort("原因") 可中止保存。'
  if (trigger === 'comment.create.before') return '可修改 content 和 nickname；文章、回复目标和邮箱保持原请求值。abort("原因") 可中止提交。'
  if (trigger === 'comment.approval.before') return '可修改 status，修改后仍需通过评论状态校验；abort("原因") 可中止审批。'
  if (trigger === 'comment.reply.before') return '可修改 reply；abort("原因") 可中止回复。'
  return '仅用于检查和拦截，修改 event.data 不会回写请求；abort("原因") 可中止操作。状态事件包含 previous，目录事件使用 action 区分 replace、add、remove。'
}

export function pipelineStatusLabel(status: string): string {
  const labels: Record<string, string> = { success: '成功', error: '错误', timeout: '超时', aborted: '中止' }
  return labels[status] ?? status
}

<script setup lang="ts">
import NumberInput from '@/components/common/NumberInput.vue'
import AdminToolbar from '@/components/admin/AdminToolbar.vue'
import { onMounted, ref } from 'vue'
import { getAdminDonations, upsertDonation, deleteDonation } from '@/api/donation'
import type { Donation, DonationInput } from '@/types/donation'
import { useTitle } from '@/composables/useTitle'
import { useToast } from '@/composables/useToast'
import { useConfirm } from '@/composables/useConfirm'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'
import EmptyState from '@/components/common/EmptyState.vue'

const { setTitle } = useTitle()
const toast = useToast()
const { confirm } = useConfirm()

const list = ref<Donation[]>([])
const loading = ref(true)
const showModal = ref(false)
const saving = ref(false)
const form = ref<DonationInput>({ name: '', amount: 0, message: '', donated_at: '' })

async function load() {
  loading.value = true
  try {
    list.value = await getAdminDonations()
  } finally {
    loading.value = false
  }
}

function openCreate() {
  form.value = { name: '', amount: 0, message: '', donated_at: '' }
  showModal.value = true
}

function openEdit(d: Donation) {
  form.value = { name: d.name, amount: d.amount, message: d.message || '', donated_at: d.donated_at || '' }
  showModal.value = true
}

async function save() {
  if (!form.value.name.trim()) {
    toast.warning('请填写捐赠者名字')
    return
  }
  saving.value = true
  try {
    await upsertDonation({ ...form.value, name: form.value.name.trim() })
    toast.success('已保存（同名记录会被覆盖）')
    showModal.value = false
    load()
  } catch (e) {
    toast.error((e as Error).message)
  } finally {
    saving.value = false
  }
}

async function remove(d: Donation) {
  const ok = await confirm({
    title: '删除捐赠记录',
    message: `确定删除「${d.name}」的捐赠记录？`,
    danger: true,
    confirmText: '删除',
  })
  if (!ok) return
  try {
    await deleteDonation(d.id)
    toast.success('已删除')
    load()
  } catch (e) {
    toast.error((e as Error).message)
  }
}

onMounted(() => {
  setTitle('捐赠管理')
  load()
})
</script>

<template>
  <div class="flex flex-col gap-5">
    <AdminToolbar label="捐赠操作">
      <span class="meta-mono" role="status">{{ loading ? '正在加载…' : `共 ${list.length} 条捐赠记录` }}</span>
      <template #actions><button type="button" class="btn btn-primary" @click="openCreate">+ 添加捐赠</button></template>
    </AdminToolbar>

    <div class="card overflow-hidden">
      <LoadingSpinner v-if="loading" />
      <EmptyState v-else-if="!list.length" title="还没有捐赠记录" description="点击右上角添加第一条记录" />
      <div v-else class="overflow-x-auto">
        <table class="w-full text-sm">
          <thead>
            <tr style="border-bottom: 1px solid var(--border)">
              <th class="text-left px-4 py-3 meta-mono font-normal">捐赠者</th>
              <th class="text-left px-4 py-3 meta-mono font-normal">金额</th>
              <th class="text-left px-4 py-3 meta-mono font-normal">留言</th>
              <th class="text-left px-4 py-3 meta-mono font-normal">日期</th>
              <th class="px-4 py-3" />
            </tr>
          </thead>
          <tbody>
            <tr v-for="d in list" :key="d.id" class="hover:bg-[var(--bg-tertiary)] transition-colors">
              <td class="px-4 py-3 font-medium" style="color: var(--text-primary)">{{ d.name }}</td>
              <td class="px-4 py-3 meta-mono" style="color: var(--accent)">¥ {{ d.amount.toFixed(2) }}</td>
              <td class="px-4 py-3 max-w-[240px] truncate" style="color: var(--text-secondary)" :title="d.message">{{ d.message || '—' }}</td>
              <td class="px-4 py-3 meta-mono" style="color: var(--text-secondary)">{{ d.donated_at || '—' }}</td>
              <td class="px-4 py-3 text-right whitespace-nowrap">
                <button class="meta-mono text-xs hover:text-[var(--accent)] mr-3" @click="openEdit(d)">编辑</button>
                <button class="meta-mono text-xs" style="color: #f87171" @click="remove(d)">删除</button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>

    <!-- modal -->
    <Teleport to="body">
      <Transition name="fade">
        <div v-if="showModal" class="modal-overlay" @click.self="showModal = false">
          <div class="modal-surface w-full max-w-md p-6 flex flex-col gap-4">
            <h3 class="font-display text-lg">添加/更新捐赠</h3>
            <label class="block"><span class="meta-mono">捐赠者名字（唯一，同名覆盖）</span>
              <input v-model="form.name" class="input mt-1" placeholder="张三" />
            </label>
            <div class="block"><label for="donation-amount" class="meta-mono">金额（元）</label>
              <NumberInput id="donation-amount" v-model.number="form.amount" label="金额（元）" min="0" step="0.01" class="mt-1 w-full" />
            </div>
            <label class="block"><span class="meta-mono">留言（可选）</span>
              <input v-model="form.message" class="input mt-1" placeholder="感谢博主的文章！" />
            </label>
            <label class="block"><span class="meta-mono">日期（可选）</span>
              <input v-model="form.donated_at" type="date" class="input mt-1" />
            </label>
            <div class="flex justify-end gap-3 mt-2">
              <button class="btn btn-ghost" @click="showModal = false">取消</button>
              <button class="btn btn-primary" :disabled="saving" @click="save">{{ saving ? '保存中…' : '保存' }}</button>
            </div>
          </div>
        </div>
      </Transition>
    </Teleport>
  </div>
</template>

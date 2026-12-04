<script setup lang="ts">
// Presentational ARIA tabs: owns selection and keyboard roving only; pages own forms and save.
// bare: no card shell/padding — for pages whose tab panels bring their own cards (e.g. editors).
interface TabItem { key: string; label: string; dirty?: boolean }
const props = defineProps<{ label: string; idPrefix: string; tabs: TabItem[]; bare?: boolean; fill?: boolean }>()
const active = defineModel<string>({ required: true })
const tabButtons: HTMLButtonElement[] = []

function moveTab(event: KeyboardEvent, index: number) {
  let target = index
  if (event.key === 'ArrowRight') target = (index + 1) % props.tabs.length
  else if (event.key === 'ArrowLeft') target = (index + props.tabs.length - 1) % props.tabs.length
  else if (event.key === 'Home') target = 0
  else if (event.key === 'End') target = props.tabs.length - 1
  else return
  event.preventDefault()
  active.value = props.tabs[target].key
  tabButtons[target]?.focus()
}
</script>

<template>
  <section :class="[bare ? 'flex flex-col gap-4 min-w-0' : 'card overflow-hidden', { 'admin-tabs--fill': fill }]">
    <div role="tablist" :aria-label="label" class="flex flex-wrap gap-1" :class="bare ? undefined : 'p-2 border-b'" :style="bare ? undefined : 'border-color: var(--border)'">
      <button v-for="(tab, index) in tabs" :id="`${idPrefix}-${tab.key}-tab`" :key="tab.key"
        :ref="(el) => { tabButtons[index] = el as HTMLButtonElement }" type="button" role="tab"
        :aria-selected="active === tab.key" :aria-controls="`${idPrefix}-${tab.key}-panel`"
        :tabindex="active === tab.key ? 0 : -1" class="admin-tab"
        :class="{ 'admin-tab-active': active === tab.key }"
        @click="active = tab.key" @keydown="moveTab($event, index)">
        {{ tab.label }}<span v-if="tab.dirty" class="admin-tab-dot" aria-hidden="true"></span><span v-if="tab.dirty" class="sr-only">（有未保存修改）</span>
      </button>
    </div>
    <div v-for="tab in tabs" v-show="active === tab.key" :id="`${idPrefix}-${tab.key}-panel`" :key="tab.key"
      role="tabpanel" :aria-labelledby="`${idPrefix}-${tab.key}-tab`" class="flex flex-col gap-4" :class="bare ? undefined : 'p-5'">
      <slot :name="tab.key" />
    </div>
  </section>
</template>

<style scoped>
.admin-tabs--fill {
  display: flex;
  flex-direction: column;
  height: var(--admin-tabs-height, 100%);
  min-height: 0;
}
.admin-tabs--fill > [role='tablist'] {
  flex-shrink: 0;
}
.admin-tabs--fill > [role='tabpanel'] {
  flex: 1;
  min-height: 0;
  overflow: auto;
  scrollbar-gutter: stable;
}

.admin-tab {
  display: inline-flex; align-items: center; padding: 9px 12px; border-radius: var(--radius-sm); font-size: 13px;
  color: var(--text-secondary); cursor: pointer; transition: background var(--transition-fast);
}
.admin-tab:hover { background: var(--bg-tertiary); color: var(--text-primary); }
.admin-tab-active { background: var(--accent); color: var(--on-accent); }
.admin-tab-active:hover { background: var(--accent-hover); color: var(--on-accent); }
.admin-tab:focus-visible { outline: 2px solid var(--accent); outline-offset: 3px; }
.admin-tab-dot { display: inline-block; width: 6px; height: 6px; margin-left: 6px; border-radius: 9999px; background: currentColor; }
</style>

<script setup lang="ts">
import AppIcon from '@/components/common/AppIcon.vue'
import { computed, onMounted, ref } from 'vue'
import { useSiteConfigStore } from '@/stores/siteConfig'
import ExternalLinks from '@/components/common/ExternalLinks.vue'
import { useSeo } from '@/composables/useSeo'
import { getDonations } from '@/api/donation'
import type { Donation } from '@/types/donation'
import MarkdownRenderer from '@/components/common/MarkdownRenderer.vue'

const site = useSiteConfigStore()
const donations = ref<Donation[]>([])

onMounted(async () => {
  try {
    donations.value = await getDonations()
  } catch {
    donations.value = []
  }
})

const donationTotal = computed(() => donations.value.reduce((sum, d) => sum + d.amount, 0))


useSeo({
  title: '关于',
  description: () => site.authorBio || site.siteDescription,
  jsonLd: () => ({
    '@context': 'https://schema.org',
    '@type': 'ProfilePage',
    mainEntity: {
      '@type': 'Person',
      name: site.authorName || site.siteName,
      description: site.authorBio,
      ...(site.authorAvatar ? { image: site.authorAvatar } : {}),
      ...(site.externalLinks.some(link => /^https?:/i.test(link.url))
        ? { sameAs: site.externalLinks.filter(link => /^https?:/i.test(link.url)).map(link => link.url) }
        : {}),
    },
  }),
})
</script>

<template>
  <div>
    <section class="relative overflow-hidden border-b" style="border-color: var(--border)">
      <div class="relative max-w-3xl mx-auto px-4 sm:px-6 py-20 text-center">
        <img
          v-if="site.authorAvatar"
          :src="site.authorAvatar"
          :alt="site.authorName"
          class="w-24 h-24 rounded-full mx-auto object-cover glow-ring"
          style="border: 2px solid var(--border)"
        />
        <div
          v-else
          class="w-24 h-24 rounded-full mx-auto flex items-center justify-center font-display text-3xl"
          style="background: var(--display-grad); color: var(--on-accent)"
        >
          {{ (site.authorName || 'G').slice(0, 1) }}
        </div>
        <h1 class="font-display text-3xl sm:text-4xl mt-6">{{ site.authorName || site.siteName }}</h1>
        <p class="mt-4 text-lg max-w-xl mx-auto" style="color: var(--text-secondary)">
          {{ site.authorBio }}
        </p>
        <ExternalLinks :links="site.externalLinks" variant="button" class="justify-center mt-7" />
      </div>
    </section>

    <div class="max-w-3xl mx-auto px-4 sm:px-6 py-12">
      <div v-if="site.aboutContent" class="card p-8 prose-custom">
        <MarkdownRenderer :content="site.aboutContent" />
      </div>
      <div v-else class="card p-8">
        <span class="kicker mb-3">站点信息</span>
        <h2 class="font-display text-2xl mt-3 mb-3">{{ site.siteName }}</h2>
        <p style="color: var(--text-secondary)">{{ site.siteDescription }}</p>
      </div>

      <!-- 捐赠鸣谢榜 -->
      <div v-if="donations.length" v-reveal class="card p-8 mt-8">
        <div class="flex items-baseline justify-between mb-6">
          <div>
            <span class="kicker mb-2">Donate</span>
            <h2 class="font-display text-2xl mt-2">捐赠鸣谢</h2>
          </div>
          <span class="meta-mono text-sm" style="color: var(--text-secondary)">
            {{ donations.length }} 位朋友 · ¥ {{ donationTotal.toFixed(2) }}
          </span>
        </div>
        <ul class="flex flex-col gap-3">
          <li
            v-for="(d, i) in donations"
            :key="d.id"
            class="flex items-center gap-4 px-4 py-3 rounded-lg"
            style="background: var(--bg-tertiary)"
          >
            <span
              class="font-display text-lg w-8 shrink-0 text-center"
              :style="{ color: i < 3 ? 'var(--accent)' : 'var(--text-tertiary, var(--text-secondary))' }"
            >
              {{ i + 1 }}
            </span>
            <div class="min-w-0 flex-1">
              <div class="text-sm font-medium truncate" style="color: var(--text-primary)">{{ d.name }}</div>
              <div v-if="d.message" class="text-xs mt-0.5 truncate" style="color: var(--text-secondary)" :title="d.message">
                {{ d.message }}
              </div>
            </div>
            <span class="meta-mono text-sm shrink-0" style="color: var(--accent)">¥ {{ d.amount.toFixed(2) }}</span>
            <span v-if="d.donated_at" class="meta-mono text-xs shrink-0 hidden sm:block" style="color: var(--text-secondary)">
              {{ d.donated_at }}
            </span>
          </li>
        </ul>
        <p class="text-center text-sm mt-6" style="color: var(--text-secondary)">
          感谢每一位支持者，是你们让这个博客走得更远 <AppIcon name="heart" />
        </p>
      </div>
    </div>
  </div>
</template>

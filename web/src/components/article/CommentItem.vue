<script setup lang="ts">
import { ref } from 'vue'
import type { Comment, CommentReply } from '@/types/comment'
import { timeAgo } from '@/utils/format'

const props = defineProps<{ comment: Comment | CommentReply; isReply?: boolean }>()
const emit = defineEmits<{
  (e: 'submit-reply', data: { reply_to: string; nickname: string; content: string }): void
  (e: 'reply', target: Comment | CommentReply): void
}>()

const showForm = ref(false)
const replyForm = ref({ nickname: '', content: '' })

function isAdmin(c: Comment | CommentReply): boolean {
  return 'is_admin' in c && !!c.is_admin
}
function avatarFor(c: Comment | CommentReply): string {
  return c.avatar || ''
}
function initial(c: Comment | CommentReply): string {
  return (c.nickname || '?').slice(0, 1).toUpperCase()
}

function toggleReply() {
  showForm.value = !showForm.value
  if (showForm.value) {
    // Restore saved nickname from localStorage
    const saved = localStorage.getItem('comment_user')
    if (saved) {
      try {
        const { nickname } = JSON.parse(saved)
        replyForm.value.nickname = nickname || ''
      } catch { /* ignore */ }
    }
  }
}

function submitReply() {
  if (!replyForm.value.nickname.trim() || !replyForm.value.content.trim()) return
  // Persist nickname for convenience
  localStorage.setItem('comment_user', JSON.stringify({
    nickname: replyForm.value.nickname.trim(),
  }))
  emit('submit-reply', {
    reply_to: props.comment.id,
    nickname: replyForm.value.nickname.trim(),
    content: replyForm.value.content.trim(),
  })
  replyForm.value.content = ''
  showForm.value = false
}
</script>

<template>
  <div class="flex gap-3" :class="isReply ? 'mt-3' : ''">
    <!-- avatar -->
    <div class="shrink-0">
      <img
        v-if="avatarFor(comment)"
        :src="avatarFor(comment)"
        :alt="comment.nickname"
        class="w-9 h-9 rounded-full object-cover"
        style="border: 1px solid var(--border)"
      />
      <div
        v-else
        class="w-9 h-9 rounded-full flex items-center justify-center font-display text-sm"
        style="background: var(--bg-tertiary); color: var(--accent)"
      >
        {{ initial(comment) }}
      </div>
    </div>

    <!-- body -->
    <div class="flex-1 min-w-0">
      <div class="flex items-center gap-2">
        <span class="text-sm font-medium" style="color: var(--text-primary)">{{ comment.nickname }}</span>
        <span
          v-if="isAdmin(comment)"
          class="tag-chip"
          style="background: var(--accent); color: var(--on-accent)"
        >
          博主
        </span>
        <span class="meta-mono">{{ timeAgo(comment.created_at) }}</span>
      </div>
      <p class="text-sm mt-1 whitespace-pre-wrap break-words" style="color: var(--text-secondary)">
        <span
          v-if="'reply_to_nickname' in comment && comment.reply_to_nickname"
          class="hover:text-[var(--accent)] transition cursor-pointer"
        >@{{ comment.reply_to_nickname }} </span>{{ comment.content }}
      </p>
      <button
        class="meta-mono mt-1.5 hover:text-[var(--accent)] transition"
        @click="toggleReply"
      >
        {{ showForm ? '取消回复' : '回复' }}
      </button>

      <!-- inline reply form -->
      <div v-if="showForm" class="mt-3 card p-4">
        <div class="meta-mono mb-2 text-sm" style="color: var(--accent)">
          回复 @{{ comment.nickname }}
        </div>
        <input v-model="replyForm.nickname" class="input mb-2" placeholder="昵称 *" />
        <textarea v-model="replyForm.content" rows="3" class="input resize-y" placeholder="写下你的回复…" />
        <div class="flex justify-end mt-2">
          <button class="btn btn-primary text-sm" @click="submitReply">
            发送回复
          </button>
        </div>
      </div>

      <!-- nested replies (only on top-level comments) -->
      <div
        v-if="'replies' in comment && comment.replies && comment.replies.length"
        class="mt-3 pl-3 border-l flex flex-col gap-3"
        style="border-color: var(--border)"
      >
        <CommentItem
          v-for="r in comment.replies"
          :key="r.id"
          :comment="r"
          is-reply
          @submit-reply="emit('submit-reply', $event)"
          @reply="emit('reply', $event)"
        />
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { RouterView } from 'vue-router'
import Toast from '@/components/common/Toast.vue'
import ConfirmDialog from '@/components/common/ConfirmDialog.vue'
import ImageLightbox from '@/components/common/ImageLightbox.vue'
</script>

<template>
  <RouterView />
  <Toast />
  <ConfirmDialog />
  <ImageLightbox />
</template>

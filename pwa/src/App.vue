<script setup lang="ts">
import AchievementHighlight from './components/AchievementHighlight.vue'
import InstallPrompt from './components/pwa/InstallPrompt.vue'
import { useThemeStore } from './stores/theme'

useThemeStore().apply()
</script>

<template>
  <router-view />
  <InstallPrompt />
  <AchievementHighlight />
</template>

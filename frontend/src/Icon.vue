<script setup lang="ts">
import sprite from "./icons.svg?no-inline";
defineProps<{ name: string }>();
</script>
<template>
  <svg
    width="18"
    height="18"
    fill="none"
    stroke="currentColor"
    stroke-width="1.8"
    stroke-linecap="round"
    stroke-linejoin="round"
    aria-hidden="true"
  >
    <use :href="sprite + '#' + name" />
  </svg>
</template>

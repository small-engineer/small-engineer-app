<script lang="ts">
  import { onMount } from 'svelte'
  import { auth } from '$lib/stores/auth'
    import "../app.css";

  onMount(() => {
    auth.init()
  })
</script>

<svelte:head>
  <title>会員ページ</title>
  <meta name="viewport" content="width=device-width, initial-scale=1" />
</svelte:head>

<div class="min-h-screen bg-slate-100 text-slate-900">
  <slot />
</div>

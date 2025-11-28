<script lang="ts">
  import { onMount } from 'svelte'
  import { goto } from '$app/navigation'
  import { auth } from '$lib/stores/auth'
  import type { AuthUser } from '$lib/api/auth'

  let user: AuthUser | null = null
  let ready = false

  onMount(() => {
    const unsub = auth.subscribe((st) => {
      user = st.user
    })

    if (!user) {
      goto('/login', { replaceState: true })
    } else {
      ready = true
    }

    return () => {
      unsub()
    }
  })

  function onLogout() {
    auth.logout()
    goto('/login', { replaceState: true })
  }
</script>

{#if !user}
  <main class="flex min-h-screen items-center justify-center px-4">
    <div class="text-sm text-slate-500">読み込み中...</div>
  </main>
{:else}
  <main class="mx-auto flex min-h-screen max-w-4xl flex-col px-4 py-8">
    <header class="mb-8 flex items-center justify-between">
      <div>
        <p class="text-xs font-medium text-slate-500">ようこそ</p>
        <h1 class="mt-1 text-2xl font-semibold tracking-tight text-slate-900">
          {user.name} さん
        </h1>
        <p class="mt-1 text-xs text-slate-500">{user.email}</p>
      </div>
      <button
        type="button"
        class="inline-flex items-center justify-center rounded-full border border-slate-300 bg-white px-3 py-1.5 text-xs font-medium text-slate-700 shadow-sm transition hover:bg-slate-50"
        on:click={onLogout}
      >
        ログアウト
      </button>
    </header>

    <section class="flex-1 rounded-2xl bg-white p-6 shadow-sm ring-1 ring-slate-200">
      <h2 class="text-lg font-semibold text-slate-900">
        会員ページ
      </h2>
      <p class="mt-2 text-sm text-slate-600">
        ここにダッシュボードや各種メニューを追加していく想定です。<br />
        まずはログイン状態の確認用として、シンプルなレイアウトだけ用意しています。
      </p>

      <div class="mt-6 grid gap-4 md:grid-cols-2">
        <div class="rounded-xl border border-slate-100 bg-slate-50 p-4">
          <h3 class="text-sm font-semibold text-slate-800">
            プロフィール
          </h3>
          <dl class="mt-3 space-y-1 text-xs text-slate-600">
            <div class="flex justify-between">
              <dt class="text-slate-500">ユーザー ID</dt>
              <dd class="font-mono text-[11px] text-slate-800">{user.id}</dd>
            </div>
            <div class="flex justify-between">
              <dt class="text-slate-500">表示名</dt>
              <dd>{user.name}</dd>
            </div>
            <div class="flex justify-between">
              <dt class="text-slate-500">メールアドレス</dt>
              <dd>{user.email}</dd>
            </div>
          </dl>
        </div>

        <div class="rounded-xl border border-slate-100 bg-slate-50 p-4">
          <h3 class="text-sm font-semibold text-slate-800">
            今後のメニュー案
          </h3>
          <ul class="mt-3 list-disc space-y-1 pl-5 text-xs text-slate-600">
            <li>プロフィール編集</li>
            <li>パスワード変更</li>
            <li>お知らせ一覧</li>
            <li>アカウント連携設定 など</li>
          </ul>
        </div>
      </div>
    </section>
  </main>
{/if}

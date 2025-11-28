<script lang="ts">
  import { goto } from '$app/navigation'
  import {
    login,
    signupRequest,
    signupComplete,
    type LoginReq,
    type SignupRequestReq,
    type SignupCompleteReq,
    type LoginRes,
    type SignupCompleteRes
  } from '$lib/api/auth'
  import { ApiError } from '$lib/api/http'
  import { auth } from '$lib/stores/auth'

  let tab: 'login' | 'signup' = 'login'

  let loginId = ''
  let loginPw = ''
  let loginErr = ''
  let loggingIn = false

  let suEmail = ''
  let suReqMsg = ''
  let suReqErr = ''
  let suRequesting = false

  let suToken = ''
  let suName = ''
  let suPw = ''
  let suCompMsg = ''
  let suCompErr = ''
  let suCompleting = false

  async function submitLogin() {
    loginErr = ''
    loggingIn = true

    const body: LoginReq = {
      login: loginId,
      password: loginPw
    }

    try {
      const res: LoginRes = await login(body)
      auth.login(res.user, res.token)
      goto('/', { replaceState: true })
    } catch (e) {
      if (e instanceof ApiError) {
        loginErr = formatErrorMessage(e)
      } else {
        loginErr = '予期しないエラーが発生しました。もう一度お試しください。'
      }
    } finally {
      loggingIn = false
    }
  }

  async function submitSignupRequest() {
    suReqErr = ''
    suReqMsg = ''
    suRequesting = true

    const body: SignupRequestReq = {
      email: suEmail
    }

    try {
      const res = await signupRequest(body)
      suReqMsg = '確認メールを送信しました。メールボックスをご確認ください。'
      if (res.message && res.message !== '') {
        suReqMsg += ` (${res.message})`
      }
    } catch (e) {
      if (e instanceof ApiError) {
        suReqErr = formatErrorMessage(e)
      } else {
        suReqErr = '確認メール送信中にエラーが発生しました。時間をおいて再度お試しください。'
      }
    } finally {
      suRequesting = false
    }
  }

  async function submitSignupComplete() {
    suCompErr = ''
    suCompMsg = ''
    suCompleting = true

    const body: SignupCompleteReq = {
      token: suToken,
      username: suName,
      password: suPw
    }

    try {
      const res: SignupCompleteRes = await signupComplete(body)
      auth.login(res.user, res.token)
      suCompMsg = 'ユーザー登録が完了しました。そのままログイン状態になりました。'
      goto('/', { replaceState: true })
    } catch (e) {
      if (e instanceof ApiError) {
        suCompErr = formatErrorMessage(e)
      } else {
        suCompErr = '登録処理中にエラーが発生しました。時間をおいて再度お試しください。'
      }
    } finally {
      suCompleting = false
    }
  }

  function formatErrorMessage(e: ApiError): string {
    if (e.status === 400) {
      return '入力内容をご確認ください。'
    }
    if (e.status === 401) {
      return 'メールアドレス / ユーザー名またはパスワードが正しくありません。'
    }
    if (e.status === 409) {
      return 'すでに登録済みの情報が含まれています。'
    }
    return 'サーバ側でエラーが発生しました。時間をおいて再度お試しください。'
  }
</script>

<main class="flex min-h-screen items-center justify-center px-4">
  <div class="w-full max-w-xl rounded-2xl bg-white p-6 shadow-sm ring-1 ring-slate-200">
    <header class="mb-6">
      <p class="text-xs font-semibold uppercase tracking-wide text-sky-600">
        Auth
      </p>
      <h1 class="mt-1 text-2xl font-semibold tracking-tight text-slate-900">
        サインイン / 新規登録
      </h1>
      <p class="mt-2 text-sm text-slate-600">
        メールアドレスによる会員登録とログインを行います。
      </p>
    </header>

    <div class="mb-4 flex gap-1 rounded-xl bg-slate-100 p-1 text-sm">
      <button
        type="button"
        class="flex-1 rounded-lg px-3 py-2 font-medium transition
          {tab === 'login'
            ? 'bg-white text-slate-900 shadow-sm'
            : 'text-slate-500 hover:text-slate-800'}"
        on:click={() => (tab = 'login')}
      >
        ログイン
      </button>
      <button
        type="button"
        class="flex-1 rounded-lg px-3 py-2 font-medium transition
          {tab === 'signup'
            ? 'bg-white text-slate-900 shadow-sm'
            : 'text-slate-500 hover:text-slate-800'}"
        on:click={() => (tab = 'signup')}
      >
        はじめての方
      </button>
    </div>

    {#if tab === 'login'}
      <section>
        <h2 class="text-lg font-semibold text-slate-900">ログイン</h2>
        <p class="mt-1 text-xs text-slate-500">
          登録済みのメールアドレスまたはユーザー名と、パスワードを入力してください。
        </p>

        <form
          class="mt-6 space-y-4"
          on:submit|preventDefault={submitLogin}
        >
          <div class="space-y-1.5">
            <label class="block text-sm font-medium text-slate-700">
              ログイン ID
              <span class="ml-1 text-xs font-normal text-slate-400">
                （メールアドレスまたはユーザー名）
              </span>
            </label>
            <input
              class="block w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm text-slate-900 shadow-sm outline-none ring-0 transition placeholder:text-slate-400 focus:border-sky-500 focus:ring-1 focus:ring-sky-500"
              bind:value={loginId}
              placeholder="example@example.com"
            />
          </div>

          <div class="space-y-1.5">
            <label class="block text-sm font-medium text-slate-700">
              パスワード
            </label>
            <input
              type="password"
              class="block w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm text-slate-900 shadow-sm outline-none ring-0 transition placeholder:text-slate-400 focus:border-sky-500 focus:ring-1 focus:ring-sky-500"
              bind:value={loginPw}
              placeholder="••••••••"
            />
          </div>

          {#if loginErr}
            <div class="rounded-lg border border-red-200 bg-red-50 px-3 py-2 text-xs text-red-700">
              {loginErr}
            </div>
          {/if}

          <button
            type="submit"
            class="inline-flex w-full items-center justify-center rounded-lg bg-sky-600 px-3 py-2 text-sm font-medium text-white shadow-sm transition hover:bg-sky-700 disabled:cursor-not-allowed disabled:bg-slate-300"
            disabled={!loginId || !loginPw || loggingIn}
          >
            {#if loggingIn}
              処理中...
            {:else}
              ログイン
            {/if}
          </button>
        </form>
      </section>
    {:else}
      <section class="space-y-6">
        <div>
          <h2 class="text-lg font-semibold text-slate-900">
            確認メールを送信
          </h2>
          <p class="mt-1 text-xs text-slate-500">
            登録に使用するメールアドレスを入力してください。確認メール内のリンクから、ユーザー名とパスワードを設定します。
          </p>

          <form
            class="mt-6 space-y-4"
            on:submit|preventDefault={submitSignupRequest}
          >
            <div class="space-y-1.5">
              <label class="block text-sm font-medium text-slate-700">
                メールアドレス
              </label>
              <input
                type="email"
                class="block w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm text-slate-900 shadow-sm outline-none ring-0 transition placeholder:text-slate-400 focus:border-sky-500 focus:ring-1 focus:ring-sky-500"
                bind:value={suEmail}
                placeholder="example@example.com"
              />
            </div>

            {#if suReqErr}
              <div class="rounded-lg border border-red-200 bg-red-50 px-3 py-2 text-xs text-red-700">
                {suReqErr}
              </div>
            {/if}
            {#if suReqMsg}
              <div class="rounded-lg border border-emerald-200 bg-emerald-50 px-3 py-2 text-xs text-emerald-700 whitespace-pre-wrap">
                {suReqMsg}
              </div>
            {/if}

            <button
              type="submit"
              class="inline-flex w-full items-center justify-center rounded-lg bg-sky-600 px-3 py-2 text-sm font-medium text-white shadow-sm transition hover:bg-sky-700 disabled:cursor-not-allowed disabled:bg-slate-300"
              disabled={!suEmail || suRequesting}
            >
              {#if suRequesting}
                送信中...
              {:else}
                確認メールを送信
              {/if}
            </button>
          </form>
        </div>

        <div class="border-t border-slate-200 pt-4">
          <h3 class="text-sm font-semibold text-slate-900">
            登録情報の設定
          </h3>
          <p class="mt-1 text-xs text-slate-500">
            メール内リンクから取得したトークンと、ユーザー名・パスワードを入力して登録を完了します。
          </p>

          <form
            class="mt-4 space-y-4"
            on:submit|preventDefault={submitSignupComplete}
          >
            <div class="space-y-1.5">
              <label class="block text-sm font-medium text-slate-700">
                確認トークン
              </label>
              <input
                class="block w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm text-slate-900 shadow-sm outline-none ring-0 transition placeholder:text-slate-400 focus:border-sky-500 focus:ring-1 focus:ring-sky-500"
                bind:value={suToken}
                placeholder="メールの URL パラメータに含まれる token の値"
              />
            </div>

            <div class="space-y-1.5">
              <label class="block text-sm font-medium text-slate-700">
                ユーザー名
              </label>
              <input
                class="block w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm text-slate-900 shadow-sm outline-none ring-0 transition placeholder:text-slate-400 focus:border-sky-500 focus:ring-1 focus:ring-sky-500"
                bind:value={suName}
                placeholder="画面に表示される名前"
              />
            </div>

            <div class="space-y-1.5">
              <label class="block text-sm font-medium text-slate-700">
                パスワード
              </label>
              <input
                type="password"
                class="block w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm text-slate-900 shadow-sm outline-none ring-0 transition placeholder:text-slate-400 focus:border-sky-500 focus:ring-1 focus:ring-sky-500"
                bind:value={suPw}
                placeholder="••••••••"
              />
            </div>

            {#if suCompErr}
              <div class="rounded-lg border border-red-200 bg-red-50 px-3 py-2 text-xs text-red-700">
                {suCompErr}
              </div>
            {/if}
            {#if suCompMsg}
              <div class="rounded-lg border border-emerald-200 bg-emerald-50 px-3 py-2 text-xs text-emerald-700 whitespace-pre-wrap">
                {suCompMsg}
              </div>
            {/if}

            <button
              type="submit"
              class="inline-flex w-full items-center justify-center rounded-lg bg-emerald-600 px-3 py-2 text-sm font-medium text-white shadow-sm transition hover:bg-emerald-700 disabled:cursor-not-allowed disabled:bg-slate-300"
              disabled={!suToken || !suName || !suPw || suCompleting}
            >
              {#if suCompleting}
                登録処理中...
              {:else}
                登録を完了する
              {/if}
            </button>
          </form>
        </div>
      </section>
    {/if}
  </div>
</main>

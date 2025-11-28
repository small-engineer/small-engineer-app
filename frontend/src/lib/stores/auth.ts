// src/lib/stores/auth.ts
import { writable } from 'svelte/store'
import type { AuthUser } from '$lib/api/auth'

type AuthState = {
  user: AuthUser | null
  token: string | null
}

const KEY = 'auth'

function readStored(): AuthState {
  if (typeof localStorage === 'undefined') {
    return { user: null, token: null }
  }
  const raw = localStorage.getItem(KEY)
  if (!raw) {
    return { user: null, token: null }
  }
  try {
    const parsed = JSON.parse(raw) as Partial<AuthState>
    return {
      user: parsed.user ?? null,
      token: parsed.token ?? null
    }
  } catch {
    return { user: null, token: null }
  }
}

function writeStored(st: AuthState) {
  if (typeof localStorage === 'undefined') {
    return
  }
  localStorage.setItem(KEY, JSON.stringify(st))
}

function clearStored() {
  if (typeof localStorage === 'undefined') {
    return
  }
  localStorage.removeItem(KEY)
}

function createAuthStore() {
  const init = typeof localStorage === 'undefined'
    ? { user: null, token: null }
    : readStored()

  const { subscribe, set } = writable<AuthState>(init)

  function initFromStorage() {
    const st = readStored()
    set(st)
  }

  function login(user: AuthUser, token: string) {
    const st: AuthState = { user, token }
    writeStored(st)
    set(st)
  }

  function logout() {
    clearStored()
    set({ user: null, token: null })
  }

  return {
    subscribe,
    init: initFromStorage,
    login,
    logout
  }
}

export const auth = createAuthStore()

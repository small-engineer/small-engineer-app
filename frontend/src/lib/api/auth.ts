// src/lib/api/auth.ts
import { request } from './http'

export type AuthUser = {
  id: string
  name: string
  email: string
}

export type LoginReq = {
  login: string
  password: string
}

export type LoginRes = {
  user: AuthUser
  token: string
}

export type SignupRequestReq = {
  email: string
}

export type SignupRequestRes = {
  message: string
}

export type SignupCompleteReq = {
  token: string
  username: string
  password: string
}

export type SignupCompleteRes = {
  user: AuthUser
  token: string
}

export function signupRequest(body: SignupRequestReq): Promise<SignupRequestRes> {
  return request<SignupRequestRes>('/auth/signup/request', {
    method: 'POST',
    body: JSON.stringify(body)
  })
}

export function signupComplete(body: SignupCompleteReq): Promise<SignupCompleteRes> {
  return request<SignupCompleteRes>('/auth/signup/complete', {
    method: 'POST',
    body: JSON.stringify(body)
  })
}

export function login(body: LoginReq): Promise<LoginRes> {
  return request<LoginRes>('/auth/login', {
    method: 'POST',
    body: JSON.stringify(body)
  })
}

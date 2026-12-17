import { browser } from '$app/environment';
import { goto } from '$app/navigation';
import type { Task, TaskInput, User } from '$lib/types';

export function getToken(): string | null {
  return browser ? localStorage.getItem('token') : null;
}
export function setToken(token: string) { localStorage.setItem('token', token); }
export function logout() { localStorage.removeItem('token'); return goto('/login'); }

export class ApiError extends Error {
  constructor(public code: string, public status: number) { super(code); }
}

async function request<T>(path: string, method = 'GET', body?: unknown, authenticated = true): Promise<T> {
  const headers = new Headers({ Accept: 'application/json' });
  if (body !== undefined) headers.set('Content-Type', 'application/json');
  const token = authenticated ? getToken() : null;
  if (token) headers.set('Authorization', 'Bearer ' + token);
  let response: Response;
  try {
    response = await fetch('/api' + path, { method, headers, body: body === undefined ? undefined : JSON.stringify(body) });
  } catch { throw new ApiError('networkError', 0); }
  if (authenticated && response.status === 401) {
    await logout();
    throw new ApiError('invalidToken', 401);
  }
  if (response.status === 204) return undefined as T;
  const data = await response.json().catch(() => null);
  if (!response.ok || data === null) throw new ApiError(data?.error || 'serverError', response.status);
  return data as T;
}

export const api = {
  login: (username: string, password: string) =>
    request<{ token: string }>('/login', 'POST', { username, password }, false),
  register: (data: { username: string; email: string; name: string; surname: string; password: string }) =>
    request('/register', 'POST', data, false),
  forgot: (email: string) => request('/forgot-password', 'POST', { email }, false),
  reset: (token: string, password: string) => request('/reset-password', 'POST', { token, password }, false),
  tasks: () => request<{ tasks: Task[] }>('/tasks'),
  createTask: (data: TaskInput) => request<Task>('/tasks', 'POST', data),
  updateTask: (id: number, data: TaskInput) => request<Task>('/tasks/' + id, 'PUT', data),
  deleteTask: (id: number) => request<void>('/tasks/' + id, 'DELETE'),
  user: () => request<User>('/user'),
  updateUser: (name: string, surname: string) => request<User>('/user', 'PUT', { name, surname })
};

export const errorKey = (error: unknown) => error instanceof ApiError ? error.code : 'serverError';
export function validPassword(value: string) {
  return [...value].length >= 8 && new TextEncoder().encode(value).length <= 72 &&
    /\p{Lu}/u.test(value) && /\p{Ll}/u.test(value) && /\p{Nd}/u.test(value) && /[\p{P}\p{S}]/u.test(value);
}

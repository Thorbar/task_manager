<script lang="ts">
  import { goto } from '$app/navigation';
  import { page } from '$app/state';
  import { t } from '$lib/i18n/i18n';
  import { api, errorKey, setToken, validPassword } from '$lib/utils/api';

  let { mode }: { mode: 'login' | 'register' | 'forgot' | 'reset' } = $props();
  let username = $state('');
  let name = $state('');
  let surname = $state('');
  let email = $state('');
  let password = $state('');
  let confirmPassword = $state('');
  let visible = $state(false);
  let busy = $state(false);
  let error = $state('');
  let success = $state('');
  let heading = $derived({ login: 'login', register: 'register', forgot: 'pwdRecovery', reset: 'restablishPwd' }[mode]);
  let explanatory = $derived({ login: 'loginIntro', register: 'registerIntro', forgot: 'forgotIntro', reset: 'resetIntro' }[mode]);

  async function submit(event: SubmitEvent) {
    event.preventDefault();
    if (busy) return;
    error = ''; success = '';
    if (mode === 'register' || mode === 'reset') {
      if (!validPassword(password)) { error = 'wrongPassword'; return; }
      if (password !== confirmPassword) { error = 'passwordMismatch'; return; }
    }
    busy = true;
    try {
      if (mode === 'login') {
        const data = await api.login(username.trim(), password);
        setToken(data.token); await goto('/tasks');
      } else if (mode === 'register') {
        await api.register({ username: username.trim(), name: name.trim(), surname: surname.trim(), email: email.trim(), password });
        success = 'registerSuccess';
      } else if (mode === 'forgot') {
        await api.forgot(email.trim()); success = 'resetPwdSuccess';
      } else {
        const token = page.url.searchParams.get('token');
        if (!token) { error = 'pwdError'; return; }
        await api.reset(token, password); success = 'updatedPassword';
      }
    } catch (e) { error = errorKey(e); }
    finally { busy = false; }
  }
</script>

<svelte:head><title>{$t(heading)} · Task Manager</title></svelte:head>
<main class="auth-shell">
  <section class="auth-card">
    <a href="/" class="back-link">← {$t('main')}</a>
    <div class="auth-icon" aria-hidden="true">{mode === 'forgot' || mode === 'reset' ? '↗' : '✓'}</div>
    <h1>{$t(heading)}</h1>
    <p class="muted auth-intro">{$t(explanatory)}</p>
    {#if success}
      <div class="notice success" role="status">{$t(success)}</div>
      <a class="btn primary full" href="/login">{$t('login')} →</a>
    {:else}
      <form class="auth-form" onsubmit={submit}>
        {#if mode === 'register'}
          <div class="field-grid">
            <label>{$t('name')}<input bind:value={name} maxlength="20" required autocomplete="given-name" /></label>
            <label>{$t('surname')}<input bind:value={surname} maxlength="50" required autocomplete="family-name" /></label>
          </div>
        {/if}
        {#if mode === 'login' || mode === 'register'}
          <label>{$t('username')}<input bind:value={username} required maxlength="50" autocomplete="username" /></label>
        {/if}
        {#if mode === 'register' || mode === 'forgot'}
          <label>{$t('email')}<input type="email" bind:value={email} required maxlength="254" autocomplete="email" /></label>
        {/if}
        {#if mode !== 'forgot'}
          <label for="auth-password">{$t(mode === 'reset' ? 'newPwd' : 'password')}</label>
          <div class="password-input">
            <input id="auth-password" type={visible ? 'text' : 'password'} bind:value={password} required autocomplete={mode === 'login' ? 'current-password' : 'new-password'} />
            <button type="button" class="password-toggle" onclick={() => visible = !visible}>{$t(visible ? 'hidePassword' : 'showPassword')}</button>
          </div>
        {/if}
        {#if mode === 'register' || mode === 'reset'}
          <label>{$t('confirmPassword')}<input type="password" bind:value={confirmPassword} required autocomplete="new-password" /></label>
          <p class="field-hint">{$t('passwordHint')}</p>
        {/if}
        {#if mode === 'login'}<a class="text-link forgot-link" href="/resetPassword">{$t('pwdRecovery')}?</a>{/if}
        {#if error}<div class="notice error" role="alert">{$t(error)}</div>{/if}
        <button class="btn primary full" type="submit" disabled={busy}>{#if busy}<span class="spinner"></span>{/if}{$t(busy ? 'loading' : mode === 'forgot' ? 'sendLink' : mode === 'reset' ? 'save' : heading)}</button>
      </form>
      <div class="auth-switch">
        {#if mode === 'login'}{$t('noAccount')} <a href="/register" class="text-link">{$t('register')}</a>
        {:else if mode === 'register'}{$t('hasAccount')} <a href="/login" class="text-link">{$t('login')}</a>
        {:else}<a href="/login" class="text-link">← {$t('login')}</a>{/if}
      </div>
    {/if}
  </section>
  <p class="auth-footer">{$t('storageNotice')}</p>
</main>

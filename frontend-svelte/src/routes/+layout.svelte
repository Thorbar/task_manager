<script lang="ts">
  import { onMount } from 'svelte';
  import { page } from '$app/state';
  import { initLocale, languages, locale, t } from '$lib/i18n/i18n';
  import '../app.css';
  onMount(initLocale);
  let { children } = $props();
</script>

<svelte:head>
  <meta name="theme-color" content="#f5f7fb" />
  <meta name="description" content="Task Manager • Organiza tus tareas, gestiona tu tiempo." />
  <meta name="referrer" content="no-referrer" />
</svelte:head>
<header class="topbar">
  <div class="topbar-inner">
    <a class="brand" href={page.url.pathname === '/tasks' ? '/tasks' : '/'} aria-label="Task Manager">
      <span class="brand-mark" aria-hidden="true">✓</span>
      <span>Task<span class="brand-accent">Manager</span></span>
    </a>
    <div class="topbar-actions">
      <label class="locale-select">
        <span class="sr-only">{$t('language')}</span>
        <span class="locale-symbol" aria-hidden="true">◎</span>
        <select bind:value={$locale}>
          {#each languages as language}
            <option value={language.code}>{language.label}</option>
          {/each}
        </select>
      </label>
      {#if page.url.pathname === '/'}
        <a class="btn secondary nav-login" href="/login">{$t('login')}</a>
      {/if}
    </div>
  </div>
</header>
{@render children()}

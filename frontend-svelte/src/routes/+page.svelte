<script lang="ts">
  import { onMount } from 'svelte';
  import { getToken } from '$lib/utils/api';
  import { t } from '$lib/i18n/i18n';
  let signedIn = $state(false);
  onMount(() => { signedIn = !!getToken(); });
</script>
<svelte:head><title>Task Manager</title></svelte:head>
<main class="landing">
  <section class="hero-copy">
    <span class="hero-kicker"><span class="online-dot"></span> {$t('personalWorkspace')}</span>
    <h1>{$t('heroTitle')} <span>{$t('heroAccent')}</span></h1>
    <p>{$t('heroDescription')}</p>
    <div class="hero-actions">
      <a class="btn primary large" href={signedIn ? '/tasks' : '/register'}>{signedIn ? $t('tasks') : $t('register')} <span aria-hidden="true">→</span></a>
      {#if !signedIn}<a class="btn secondary large" href="/login">{$t('login')}</a>{/if}
    </div>
    <ul class="hero-points">
      <li><span>✓</span> {$t('featureOrganize')}</li>
      <li><span>✓</span> {$t('featureTrack')}</li>
      <li><span>✓</span> {$t('featureAccess')}</li>
    </ul>
  </section>
  <section class="hero-art" aria-label={$t('preview')}>
    <div class="preview-card">
      <div class="preview-head">
        <div><div class="preview-label">{$t('preview')}</div><h2>{$t('tasks')}</h2></div>
        <span class="preview-plus" aria-hidden="true">+</span>
      </div>
      <div class="preview-metrics">
        <div><span>{$t('task')}</span><strong>3</strong></div>
        <div><span>{$t('completedTasks')}</span><strong class="teal-text">2</strong></div>
      </div>
      <div class="preview-progress"><span></span></div>
      {#each ['sample1', 'sample2', 'sample3'] as key, i}
        <div class="preview-row">
          <span class:done={i < 2} class="check-circle">{i < 2 ? '✓' : ''}</span>
          <div class="preview-row-text"><strong class:crossed={i < 2}>{$t(key)}</strong><small>{$t(i < 2 ? 'taskCompleted' : 'taskPending')}</small></div>
          <span class="preview-dots">···</span>
        </div>
      {/each}
    </div>
  </section>
</main>
<footer class="site-footer"><span>Task Manager</span><span>{$t('storageNotice')}</span></footer>

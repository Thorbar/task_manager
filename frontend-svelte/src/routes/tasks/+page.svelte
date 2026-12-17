<script lang="ts">
  import { onMount, tick } from 'svelte';
  import { goto } from '$app/navigation';
  import { api, errorKey, getToken, logout } from '$lib/utils/api';
  import { t, locale } from '$lib/i18n/i18n';
  import type { Task, TaskInput, User, Status } from '$lib/types';

  type Filter = 'all' | Status;
  let tasks = $state<Task[]>([]);
  let user = $state<User | null>(null);
  let tab = $state<'tasks' | 'profile'>('tasks');
  let filter = $state<Filter>('all');
  let search = $state('');
  let sort = $state<'newest' | 'oldest' | 'alphabetical'>('newest');
  let loading = $state(true);
  let loadError = $state('');
  let error = $state('');
  let notice = $state('');
  let working = $state(false);
  let profileName = $state('');
  let profileSurname = $state('');
  let dialog: HTMLDialogElement;
  let confirmDialog: HTMLDialogElement;
  let editorTitle: HTMLInputElement;
  let draft = $state<TaskInput>({ title: '', description: '', status: 'pending' });
  let editId = $state<number | null>(null);
  let deleteTarget = $state<Task | null>(null);

  let completed = $derived(tasks.filter(task => task.status === 'completed').length);
  let pending = $derived(tasks.length - completed);
  let progress = $derived(tasks.length ? Math.round(completed / tasks.length * 100) : 0);
  let visibleTasks = $derived.by(() => {
    const needle = search.trim().toLocaleLowerCase($locale);
    const list = tasks.filter(task =>
      (filter === 'all' || filter === task.status) &&
      (!needle || (task.title + ' ' + task.description).toLocaleLowerCase($locale).includes(needle))
    );
    return list.sort((a, b) => sort === 'alphabetical'
      ? a.title.localeCompare(b.title, $locale)
      : sort === 'oldest' ? new Date(a.created_at).getTime() - new Date(b.created_at).getTime() || a.id-b.id
      : new Date(b.created_at).getTime() - new Date(a.created_at).getTime() || b.id-a.id);
  });

  async function load() {
    loading = true; loadError = '';
    try {
      const [taskData, profile] = await Promise.all([api.tasks(), api.user()]);
      tasks = taskData.tasks ?? [];
      user = profile;
      profileName = profile.name; profileSurname = profile.surname;
    } catch (e) { loadError = errorKey(e); }
    finally { loading = false; }
  }
  onMount(() => {
    if (!getToken()) { goto('/login'); return; }
    void load();
  });
  const date = (value: string, lang: string) => new Date(value).toLocaleDateString(lang, { day: 'numeric', month: 'short', year: 'numeric' });
  function resetMessages() { error = ''; notice = ''; }
  function showTab(next: 'tasks' | 'profile') { tab = next; resetMessages(); }
  function selectFilter(next: Filter) { filter = next; tab = 'tasks'; resetMessages(); }
  async function edit(task?: Task) {
    if (working) return;
    resetMessages();
    editId = task?.id ?? null;
    draft = task ? { title: task.title, description: task.description, status: task.status } : { title: '', description: '', status: 'pending' };
    dialog.showModal();
    await tick(); editorTitle?.focus();
  }
  async function saveTask(event: SubmitEvent) {
    event.preventDefault();
    if (working) return;
    if (!draft.title.trim()) { error = 'invalidTask'; return; }
    working = true; resetMessages();
    try {
      const written = editId === null ? await api.createTask(draft) : await api.updateTask(editId, draft);
      tasks = editId === null ? [written, ...tasks] : tasks.map(task => task.id === written.id ? written : task);
      notice = editId === null ? 'taskCreated' : 'taskUpdated';
      if (editId === null) { filter = 'all'; search = ''; sort = 'newest'; }
      dialog.close();
    } catch (e) { error = errorKey(e); }
    finally { working = false; }
  }
  async function toggle(task: Task) {
    if (working) return;
    resetMessages(); working = true;
    try {
      const updated = await api.updateTask(task.id, {
        title: task.title, description: task.description, status: task.status === 'completed' ? 'pending' : 'completed'
      });
      tasks = tasks.map(item => item.id === updated.id ? updated : item);
      notice = 'taskUpdated';
    } catch (e) { error = errorKey(e); }
    finally { working = false; }
  }
  function askDelete(task: Task) { if (!working) { resetMessages(); deleteTarget = task; confirmDialog.showModal(); } }
  async function remove() {
    if (!deleteTarget || working) return;
    working = true; resetMessages();
    try {
      await api.deleteTask(deleteTarget.id);
      tasks = tasks.filter(task => task.id !== deleteTarget?.id);
      notice = 'taskDeleted';
      confirmDialog.close(); deleteTarget = null;
    } catch (e) { error = errorKey(e); }
    finally { working = false; }
  }
  async function saveProfile(event: SubmitEvent) {
    event.preventDefault();
    if (working) return;
    working = true; resetMessages();
    try {
      user = await api.updateUser(profileName.trim(), profileSurname.trim());
      profileName = user.name; profileSurname = user.surname; notice = 'dataUpdated';
    } catch (e) { error = errorKey(e); }
    finally { working = false; }
  }
</script>

<svelte:head><title>{$t('tasks')} · Task Manager</title></svelte:head>

<main class="workspace">
  <aside class="sidebar">
    <div class="sidebar-label">{$t('personalWorkspace')}</div>
    <nav aria-label={$t('navigation')}>
      <button class:active={tab === 'tasks' && filter === 'all'} onclick={() => selectFilter('all')}><span aria-hidden="true">▦</span>{$t('tasks')}<small>{tasks.length}</small></button>
      <button class:active={tab === 'tasks' && filter === 'pending'} onclick={() => selectFilter('pending')}><span aria-hidden="true">○</span>{$t('pendingTasks')}<small>{pending}</small></button>
      <button class:active={tab === 'tasks' && filter === 'completed'} onclick={() => selectFilter('completed')}><span aria-hidden="true">✓</span>{$t('completedTasks')}<small>{completed}</small></button>
      <div class="sidebar-divider"></div>
      <button class:active={tab === 'profile'} onclick={() => showTab('profile')}><span aria-hidden="true">◉</span>{$t('profile')}</button>
    </nav>
    <div class="sidebar-bottom">
      {#if user}
        <div class="account">
          <span class="avatar">{(user.name[0] || user.username[0] || '?').toUpperCase()}</span>
          <div><strong>{user.name} {user.surname}</strong><small>@{user.username}</small></div>
        </div>
      {/if}
      <button class="logout" onclick={logout}><span aria-hidden="true">↪</span>{$t('logout')}</button>
    </div>
  </aside>

  <section class="workspace-content">
    <div class="page-heading">
      <div>
        
        <h1>{tab === 'tasks' ? $t('tasks') : $t('profile')}</h1>
        <p class="muted">{tab === 'tasks' ? $t('workspaceIntro') : $t('profileIntro')}</p>
      </div>
      {#if tab === 'tasks'}<button class="btn primary" onclick={() => edit()} disabled={loading || !!loadError || working}><span class="plus">+</span> {$t('newTask')}</button>{/if}
    </div>

    {#if loading}
      <div class="panel state-panel"><span class="spinner large-spinner"></span><p>{$t('loading')}</p></div>
    {:else if loadError}
      <div class="panel state-panel"><p role="alert">{$t(loadError)}</p><button class="btn secondary" onclick={load}>{$t('retry')}</button></div>
    {:else}
      {#if notice}<div class="notice success" role="status">✓ {$t(notice)} <button class="dismiss" aria-label={$t('close')} onclick={() => notice = ''}>×</button></div>{/if}
      {#if error}<div class="notice error" role="alert">{$t(error)} <button class="dismiss" aria-label={$t('close')} onclick={() => error = ''}>×</button></div>{/if}
      {#if tab === 'tasks'}
        <div class="stats">
          <div class="stat"><div class="stat-top"><span>{$t('totalTasks')}</span><span class="stat-icon purple">▦</span></div><strong>{tasks.length}</strong></div>
          <div class="stat"><div class="stat-top"><span>{$t('pendingTasks')}</span><span class="stat-icon amber">○</span></div><strong>{pending}</strong></div>
          <div class="stat"><div class="stat-top"><span>{$t('completedTasks')}</span><span class="stat-icon teal">✓</span></div><strong>{completed}</strong></div>
          <div class="stat progress-stat"><div class="stat-top"><span>{$t('progress')}</span><span class="stat-icon blue">↗</span></div><strong>{progress}%</strong><progress max="100" value={progress} aria-label={$t('progress')}></progress></div>
        </div>

        <div class="panel tasks-panel">
          <div class="panel-heading"><div><h2>{$t('taskList')}</h2><p class="muted">{visibleTasks.length} / {tasks.length} {$t('task').toLocaleLowerCase($locale)}</p></div></div>
          <div class="toolbar">
            <div class="filters" aria-label={$t('filter')}>
              {#each ['all', 'pending', 'completed'] as option}
                <button class:selected={filter === option} aria-pressed={filter === option} onclick={() => selectFilter(option as Filter)}>{$t(option === 'all' ? 'all' : option === 'pending' ? 'pendingTasks' : 'completedTasks')}</button>
              {/each}
            </div>
            <div class="tools">
              <label class="search"><span aria-hidden="true">⌕</span><input bind:value={search} placeholder={$t('searchTasks')} aria-label={$t('searchTasks')} /></label>
              <select bind:value={sort} aria-label={$t('sort')}>
                <option value="newest">{$t('newest')}</option><option value="oldest">{$t('oldest')}</option><option value="alphabetical">{$t('alphabetical')}</option>
              </select>
            </div>
          </div>
          {#if !visibleTasks.length}
            <div class="empty-state">
              <div class="empty-icon" aria-hidden="true">✓</div>
              <h3>{$t(tasks.length ? 'noResults' : 'noTasks')}</h3>
              <p>{$t(tasks.length ? 'noResultsHint' : 'noTasksHint')}</p>
              {#if !tasks.length}<button class="btn primary" onclick={() => edit()} disabled={working}>+ {$t('newTask')}</button>
              {:else}<button class="btn secondary" onclick={() => { search = ''; selectFilter('all'); }}>{$t('clearFilters')}</button>{/if}
            </div>
          {:else}
            <div class="task-list-head"><span>{$t('task')}</span><span>{$t('status')}</span><span>{$t('created_at')}</span><span>{$t('options')}</span></div>
            <ul class="task-list">
              {#each visibleTasks as task (task.id)}
                <li class="task-row">
                  <div class="task-info">
                    <button class="check-circle" class:done={task.status === 'completed'} disabled={working} title={$t('toggleStatus')} aria-label={$t('toggleStatus') + ': ' + task.title} aria-pressed={task.status === 'completed'} onclick={() => toggle(task)}>{task.status === 'completed' ? '✓' : ''}</button>
                    <div class="task-text"><strong class:crossed={task.status === 'completed'}>{task.title}</strong>{#if task.description}<p>{task.description}</p>{/if}</div>
                  </div>
                  <div><span class="status-badge" class:completed={task.status === 'completed'}><span></span>{$t(task.status === 'completed' ? 'taskCompleted' : 'taskPending')}</span></div>
                  <time datetime={task.created_at}>{date(task.created_at, $locale)}</time>
                  <div class="row-actions">
                    <button class="icon-btn" title={$t('edit')} aria-label={$t('edit') + ': ' + task.title} onclick={() => edit(task)} disabled={working}>✎</button>
                    <button class="icon-btn danger" title={$t('delete')} aria-label={$t('delete') + ': ' + task.title} onclick={() => askDelete(task)} disabled={working}>×</button>
                  </div>
                </li>
              {/each}
            </ul>
          {/if}
        </div>
      {:else if user}
        <div class="panel profile-panel">
          <div class="profile-header"><span class="avatar big-avatar">{(user.name[0] || user.username[0]).toUpperCase()}</span><div><h2>{user.name} {user.surname}</h2><p class="muted">@{user.username} · {$t('memberSince')} {date(user.created_at, $locale)}</p></div></div>
          <form class="profile-form" onsubmit={saveProfile}>
            <div class="field-grid"><label>{$t('name')}<input bind:value={profileName} required maxlength="20" autocomplete="given-name" /></label><label>{$t('surname')}<input bind:value={profileSurname} required maxlength="50" autocomplete="family-name" /></label></div>
            <label>{$t('username')}<input value={user.username} readonly /></label>
            <label>{$t('email')}<input value={user.email} readonly /></label>
            <div class="profile-submit"><button class="btn primary" type="submit" disabled={working || (profileName === user.name && profileSurname === user.surname)}>{$t('save')}</button></div>
          </form>
        </div>
      {/if}
    {/if}
  </section>
</main>

<dialog aria-labelledby="task-dialog-title" bind:this={dialog} oncancel={(event) => { if (working) event.preventDefault(); }}>
  <form class="modal-form" onsubmit={saveTask}>
    <div class="modal-heading"><h2 id="task-dialog-title">{editId === null ? $t('newTask') : $t('editTask')}</h2><button class="icon-btn" type="button" aria-label={$t('close')} onclick={() => dialog.close()} disabled={working}>×</button></div>
    <label>{$t('title')}<input bind:this={editorTitle} bind:value={draft.title} required maxlength="255" placeholder={$t('titleHint')} /></label>
    <label>{$t('description')}<textarea bind:value={draft.description} rows="4" maxlength="4000" placeholder={$t('descriptionHint')}></textarea></label>
    <label>{$t('status')}<select bind:value={draft.status}><option value="pending">{$t('taskPending')}</option><option value="completed">{$t('taskCompleted')}</option></select></label>
    {#if error}<div class="notice error" role="alert">{$t(error)}</div>{/if}
    <div class="modal-actions"><button class="btn secondary" type="button" onclick={() => dialog.close()} disabled={working}>{$t('cancel')}</button><button class="btn primary" type="submit" disabled={working}>{$t(working ? 'loading' : 'save')}</button></div>
  </form>
</dialog>
<dialog aria-labelledby="delete-dialog-title" bind:this={confirmDialog} oncancel={(event) => { if (working) event.preventDefault(); }}>
  <div class="modal-form">
    <div class="modal-heading"><h2 id="delete-dialog-title">{$t('deleteTask')}</h2><button class="icon-btn" aria-label={$t('close')} onclick={() => confirmDialog.close()} disabled={working}>×</button></div>
    <p class="muted">{$t('deleteConfirm')}</p><strong class="delete-title">{deleteTarget?.title ?? ''}</strong>
    {#if error}<div class="notice error" role="alert">{$t(error)}</div>{/if}
    <div class="modal-actions"><button class="btn secondary" onclick={() => confirmDialog.close()} disabled={working}>{$t('cancel')}</button><button class="btn destructive" onclick={remove} disabled={working}>{$t(working ? 'loading' : 'delete')}</button></div>
  </div>
</dialog>

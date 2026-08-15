<script>
	import { onMount } from 'svelte';
	
	let applications = [];
	let showModal = false;
	let editingApp = null;
	let newApp = {
		name: '',
		description: ''
	};

	async function loadApplications() {
		try {
			const res = await fetch('/api/applications');
			applications = await res.json();
		} catch (e) {
			console.error(e);
		}
	}

	async function saveApp() {
		const url = editingApp ? `/api/applications/${editingApp.id}` : '/api/applications';
		const method = editingApp ? 'PUT' : 'POST';
		
		await fetch(url, {
			method,
			headers: { 'Content-Type': 'application/json' },
			body: JSON.stringify(newApp)
		});
		
		closeModal();
		loadApplications();
	}

	async function deleteApp(id) {
		if (confirm('Are you sure? This will delete all associated logs and rules.')) {
			await fetch(`/api/applications/${id}`, { method: 'DELETE' });
			loadApplications();
		}
	}

	function openCreate() {
		editingApp = null;
		newApp = { name: '', description: '' };
		showModal = true;
	}

	function openEdit(app) {
		editingApp = app;
		newApp = { ...app };
		showModal = true;
	}

	function closeModal() {
		showModal = false;
		editingApp = null;
	}

	onMount(() => {
		loadApplications();
	});
</script>

<div>
	<div style="display: flex; justify-content: space-between; align-items: center; margin-bottom: 20px;">
		<h1 style="font-size: 28px; color: #1a202c;">Applications</h1>
		<button on:click={openCreate} style="padding: 10px 20px; background: #3182ce; color: white; border: none; border-radius: 6px; cursor: pointer; font-size: 14px;">+ Add Application</button>
	</div>

	<div style="display: grid; grid-template-columns: repeat(auto-fill, minmax(300px, 1fr)); gap: 20px;">
		{#if applications.length === 0}
			<div style="grid-column: 1 / -1; padding: 60px; text-align: center; background: white; border-radius: 8px; box-shadow: 0 2px 4px rgba(0,0,0,0.1); color: #718096;">
				No applications configured yet. Create one to get started!
			</div>
		{:else}
			{#each applications as app}
				<div style="background: white; padding: 20px; border-radius: 8px; box-shadow: 0 2px 4px rgba(0,0,0,0.1);">
					<div style="display: flex; justify-content: space-between; align-items: start; margin-bottom: 12px;">
						<h3 style="font-size: 18px; font-weight: 600; color: #2d3748;">{app.name}</h3>
						<div style="display: flex; gap: 6px;">
							<button on:click={() => openEdit(app)} style="padding: 4px 10px; background: #e2e8f0; border: none; border-radius: 4px; cursor: pointer; font-size: 12px;">Edit</button>
							<button on:click={() => deleteApp(app.id)} style="padding: 4px 10px; background: #feb2b2; color: #c53030; border: none; border-radius: 4px; cursor: pointer; font-size: 12px;">Delete</button>
						</div>
					</div>
					<p style="font-size: 14px; color: #718096; margin-bottom: 16px; line-height: 1.5;">{app.description || 'No description'}</p>
					<div style="display: flex; gap: 10px;">
						<span style="font-size: 11px; color: #a0aec0;">Created: {new Date(app.created_at).toLocaleDateString()}</span>
					</div>
				</div>
			{/each}
		{/if}
	</div>

	{#if showModal}
		<div style="position: fixed; top: 0; left: 0; right: 0; bottom: 0; background: rgba(0,0,0,0.5); display: flex; align-items: center; justify-content: center; z-index: 1000;" on:click|self={closeModal}>
			<div style="background: white; padding: 24px; border-radius: 8px; width: 450px;">
				<h2 style="font-size: 20px; margin-bottom: 20px;">{editingApp ? 'Edit Application' : 'Add Application'}</h2>
				
				<div style="margin-bottom: 16px;">
					<label style="display: block; font-size: 13px; font-weight: 500; margin-bottom: 6px; color: #4a5568;">Name</label>
					<input bind:value={newApp.name} placeholder="e.g. order-service" style="width: 100%; padding: 8px 12px; border: 1px solid #e2e8f0; border-radius: 6px; font-size: 14px;">
				</div>
				
				<div style="margin-bottom: 20px;">
					<label style="display: block; font-size: 13px; font-weight: 500; margin-bottom: 6px; color: #4a5568;">Description</label>
					<textarea bind:value={newApp.description} placeholder="Brief description of the service" style="width: 100%; padding: 8px 12px; border: 1px solid #e2e8f0; border-radius: 6px; font-size: 14px; min-height: 80px;"></textarea>
				</div>
				
				<div style="display: flex; gap: 10px; justify-content: flex-end;">
					<button on:click={closeModal} style="padding: 10px 20px; background: #e2e8f0; border: none; border-radius: 6px; cursor: pointer; font-size: 14px;">Cancel</button>
					<button on:click={saveApp} style="padding: 10px 20px; background: #3182ce; color: white; border: none; border-radius: 6px; cursor: pointer; font-size: 14px;">{editingApp ? 'Update' : 'Create'}</button>
				</div>
			</div>
		</div>
	{/if}
</div>

<script>
	import { onMount } from 'svelte';
	
	let rules = [];
	let applications = [];
	let showModal = false;
	let editingRule = null;
	let newRule = {
		name: '',
		description: '',
		application_id: '',
		rule_type: 'keyword',
		enabled: true,
		severity: 'warning',
		conditions: {},
		suppress_window: 300,
		upgrade_threshold: null,
		webhook_url: ''
	};

	async function loadRules() {
		try {
			const res = await fetch('/api/alert-rules');
			rules = await res.json();
		} catch (e) {
			console.error(e);
		}
	}

	async function loadApplications() {
		try {
			const res = await fetch('/api/applications');
			applications = await res.json();
		} catch (e) {
			console.error(e);
		}
	}

	async function saveRule() {
		const url = editingRule ? `/api/alert-rules/${editingRule.id}` : '/api/alert-rules';
		const method = editingRule ? 'PUT' : 'POST';
		
		await fetch(url, {
			method,
			headers: { 'Content-Type': 'application/json' },
			body: JSON.stringify(newRule)
		});
		
		closeModal();
		loadRules();
	}

	async function deleteRule(id) {
		if (confirm('Are you sure?')) {
			await fetch(`/api/alert-rules/${id}`, { method: 'DELETE' });
			loadRules();
		}
	}

	async function toggleEnabled(rule) {
		rule.enabled = !rule.enabled;
		await fetch(`/api/alert-rules/${rule.id}`, {
			method: 'PUT',
			headers: { 'Content-Type': 'application/json' },
			body: JSON.stringify(rule)
		});
		loadRules();
	}

	function openCreate() {
		editingRule = null;
		newRule = {
			name: '',
			description: '',
			application_id: '',
			rule_type: 'keyword',
			enabled: true,
			severity: 'warning',
			conditions: {},
			suppress_window: 300,
			upgrade_threshold: null,
			webhook_url: ''
		};
		showModal = true;
	}

	function openEdit(rule) {
		editingRule = rule;
		newRule = { ...rule };
		showModal = true;
	}

	function closeModal() {
		showModal = false;
		editingRule = null;
	}

	function getSeverityColor(s) {
		const colors = {
			'critical': '#e53e3e',
			'error': '#dd6b20',
			'warning': '#d69e2e',
			'info': '#3182ce'
		};
		return colors[s] || '#718096';
	}

	onMount(() => {
		loadRules();
		loadApplications();
	});
</script>

<div>
	<div style="display: flex; justify-content: space-between; align-items: center; margin-bottom: 20px;">
		<h1 style="font-size: 28px; color: #1a202c;">Alert Rules</h1>
		<button on:click={openCreate} style="padding: 10px 20px; background: #3182ce; color: white; border: none; border-radius: 6px; cursor: pointer; font-size: 14px;">+ Create Rule</button>
	</div>

	<div style="background: white; border-radius: 8px; box-shadow: 0 2px 4px rgba(0,0,0,0.1); overflow: hidden;">
		{#if rules.length === 0}
			<div style="padding: 40px; text-align: center; color: #718096;">No alert rules configured</div>
		{:else}
			<table style="width: 100%; border-collapse: collapse;">
				<thead>
					<tr style="background: #f7fafc;">
						<th style="padding: 12px 16px; text-align: left; font-size: 12px; font-weight: 600; color: #4a5568;">Name</th>
						<th style="padding: 12px 16px; text-align: left; font-size: 12px; font-weight: 600; color: #4a5568;">Type</th>
						<th style="padding: 12px 16px; text-align: left; font-size: 12px; font-weight: 600; color: #4a5568;">Severity</th>
						<th style="padding: 12px 16px; text-align: left; font-size: 12px; font-weight: 600; color: #4a5568;">Status</th>
						<th style="padding: 12px 16px; text-align: left; font-size: 12px; font-weight: 600; color: #4a5568;">Actions</th>
					</tr>
				</thead>
				<tbody>
					{#each rules as rule}
						<tr style="border-bottom: 1px solid #e2e8f0;">
							<td style="padding: 12px 16px; font-size: 14px;">
								<div style="font-weight: 500;">{rule.name}</div>
								<div style="font-size: 12px; color: #718096;">{rule.description}</div>
							</td>
							<td style="padding: 12px 16px; font-size: 13px; text-transform: capitalize;">{rule.rule_type}</td>
							<td style="padding: 12px 16px;">
								<span style="padding: 2px 8px; border-radius: 4px; font-size: 11px; font-weight: 600; color: white; background: {getSeverityColor(rule.severity)}; text-transform: capitalize;">{rule.severity}</span>
							</td>
							<td style="padding: 12px 16px;">
								<button on:click={() => toggleEnabled(rule)} style="padding: 4px 12px; border: none; border-radius: 4px; cursor: pointer; font-size: 12px; background: {rule.enabled ? '#38a169' : '#e2e8f0'}; color: {rule.enabled ? 'white' : '#718096'};">
									{rule.enabled ? 'Enabled' : 'Disabled'}
								</button>
							</td>
							<td style="padding: 12px 16px;">
								<button on:click={() => openEdit(rule)} style="padding: 6px 12px; margin-right: 8px; background: #e2e8f0; border: none; border-radius: 4px; cursor: pointer; font-size: 12px;">Edit</button>
								<button on:click={() => deleteRule(rule.id)} style="padding: 6px 12px; background: #feb2b2; color: #c53030; border: none; border-radius: 4px; cursor: pointer; font-size: 12px;">Delete</button>
							</td>
						</tr>
					{/each}
				</tbody>
			</table>
		{/if}
	</div>

	{#if showModal}
		<div style="position: fixed; top: 0; left: 0; right: 0; bottom: 0; background: rgba(0,0,0,0.5); display: flex; align-items: center; justify-content: center; z-index: 1000;" on:click|self={closeModal}>
			<div style="background: white; padding: 24px; border-radius: 8px; width: 500px; max-height: 80vh; overflow-y: auto;">
				<h2 style="font-size: 20px; margin-bottom: 20px;">{editingRule ? 'Edit Rule' : 'Create New Rule'}</h2>
				
				<div style="margin-bottom: 16px;">
					<label style="display: block; font-size: 13px; font-weight: 500; margin-bottom: 6px; color: #4a5568;">Name</label>
					<input bind:value={newRule.name} style="width: 100%; padding: 8px 12px; border: 1px solid #e2e8f0; border-radius: 6px; font-size: 14px;">
				</div>
				
				<div style="margin-bottom: 16px;">
					<label style="display: block; font-size: 13px; font-weight: 500; margin-bottom: 6px; color: #4a5568;">Description</label>
					<textarea bind:value={newRule.description} style="width: 100%; padding: 8px 12px; border: 1px solid #e2e8f0; border-radius: 6px; font-size: 14px; min-height: 60px;"></textarea>
				</div>
				
				<div style="margin-bottom: 16px;">
					<label style="display: block; font-size: 13px; font-weight: 500; margin-bottom: 6px; color: #4a5568;">Application</label>
					<select bind:value={newRule.application_id} style="width: 100%; padding: 8px 12px; border: 1px solid #e2e8f0; border-radius: 6px; font-size: 14px;">
						{#each applications as app}
							<option value={app.id}>{app.name}</option>
						{/each}
					</select>
				</div>
				
				<div style="display: grid; grid-template-columns: 1fr 1fr; gap: 16px; margin-bottom: 16px;">
					<div>
						<label style="display: block; font-size: 13px; font-weight: 500; margin-bottom: 6px; color: #4a5568;">Rule Type</label>
						<select bind:value={newRule.rule_type} style="width: 100%; padding: 8px 12px; border: 1px solid #e2e8f0; border-radius: 6px; font-size: 14px;">
							<option value="keyword">Keyword</option>
							<option value="frequency">Frequency</option>
						</select>
					</div>
					<div>
						<label style="display: block; font-size: 13px; font-weight: 500; margin-bottom: 6px; color: #4a5568;">Severity</label>
						<select bind:value={newRule.severity} style="width: 100%; padding: 8px 12px; border: 1px solid #e2e8f0; border-radius: 6px; font-size: 14px;">
							<option value="info">Info</option>
							<option value="warning">Warning</option>
							<option value="error">Error</option>
							<option value="critical">Critical</option>
						</select>
					</div>
				</div>
				
				<div style="margin-bottom: 20px;">
					<label style="display: block; font-size: 13px; font-weight: 500; margin-bottom: 6px; color: #4a5568;">Webhook URL (optional)</label>
					<input bind:value={newRule.webhook_url} placeholder="https://..." style="width: 100%; padding: 8px 12px; border: 1px solid #e2e8f0; border-radius: 6px; font-size: 14px;">
				</div>
				
				<div style="display: flex; gap: 10px; justify-content: flex-end;">
					<button on:click={closeModal} style="padding: 10px 20px; background: #e2e8f0; border: none; border-radius: 6px; cursor: pointer; font-size: 14px;">Cancel</button>
					<button on:click={saveRule} style="padding: 10px 20px; background: #3182ce; color: white; border: none; border-radius: 6px; cursor: pointer; font-size: 14px;">{editingRule ? 'Update' : 'Create'}</button>
				</div>
			</div>
		</div>
	{/if}
</div>

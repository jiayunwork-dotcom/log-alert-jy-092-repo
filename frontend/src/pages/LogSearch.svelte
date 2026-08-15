<script>
	import { onMount } from 'svelte';
	
	let query = '';
	let applicationId = '';
	let environment = '';
	let level = '';
	let logs = [];
	let total = 0;
	let page = 1;
	let pageSize = 50;
	let loading = false;
	let applications = [];
	let expandedLog = null;

	async function loadApplications() {
		try {
			const res = await fetch('/api/applications');
			applications = await res.json();
		} catch (e) {
			console.error(e);
		}
	}

	async function searchLogs() {
		loading = true;
		try {
			let url = `/api/logs/search?query=${query}&page=${page}&page_size=${pageSize}`;
			if (applicationId) url += `&application_id=${applicationId}`;
			if (environment) url += `&environment=${environment}`;
			if (level) url += `&level=${level}`;
			const res = await fetch(url);
			const data = await res.json();
			logs = data.logs || [];
			total = data.total || 0;
		} catch (e) {
			console.error(e);
		} finally {
			loading = false;
		}
	}

	function toggleExpand(log) {
		if (expandedLog?.id === log.id) {
			expandedLog = null;
		} else {
			expandedLog = log;
		}
	}

	function getLevelColor(l) {
		const colors = {
			'ERROR': '#e53e3e',
			'WARN': '#d69e2e',
			'INFO': '#3182ce',
			'DEBUG': '#718096'
		};
		return colors[l] || '#718096';
	}

	onMount(() => {
		loadApplications();
		searchLogs();
	});
</script>

<div>
	<h1 style="font-size: 28px; margin-bottom: 20px; color: #1a202c;">Log Search</h1>
	
	<div style="background: white; padding: 20px; border-radius: 8px; box-shadow: 0 2px 4px rgba(0,0,0,0.1); margin-bottom: 20px;">
		<div style="display: flex; gap: 10px; flex-wrap: wrap; margin-bottom: 15px;">
			<input bind:value={query} placeholder="Search logs..." style="flex: 1; min-width: 200px; padding: 10px 15px; border: 1px solid #e2e8f0; border-radius: 6px; font-size: 14px;" on:keyup={(e) => e.key === 'Enter' && searchLogs()}>
			<select bind:value={applicationId} style="padding: 10px 15px; border: 1px solid #e2e8f0; border-radius: 6px; font-size: 14px; min-width: 150px;">
				<option value="">All Applications</option>
				{#each applications as app}
					<option value={app.id}>{app.name}</option>
				{/each}
			</select>
			<select bind:value={environment} style="padding: 10px 15px; border: 1px solid #e2e8f0; border-radius: 6px; font-size: 14px; min-width: 120px;">
				<option value="">All Environments</option>
				<option value="dev">Development</option>
				<option value="test">Testing</option>
				<option value="prod">Production</option>
			</select>
			<select bind:value={level} style="padding: 10px 15px; border: 1px solid #e2e8f0; border-radius: 6px; font-size: 14px; min-width: 120px;">
				<option value="">All Levels</option>
				<option value="ERROR">ERROR</option>
				<option value="WARN">WARN</option>
				<option value="INFO">INFO</option>
				<option value="DEBUG">DEBUG</option>
			</select>
			<button on:click={searchLogs} style="padding: 10px 20px; background: #3182ce; color: white; border: none; border-radius: 6px; cursor: pointer; font-size: 14px;">Search</button>
		</div>
	</div>

	<div style="background: white; border-radius: 8px; box-shadow: 0 2px 4px rgba(0,0,0,0.1); overflow: hidden;">
		{#if loading}
			<div style="padding: 40px; text-align: center; color: #718096;">Loading...</div>
		{:else if logs.length === 0}
			<div style="padding: 40px; text-align: center; color: #718096;">No logs found</div>
		{:else}
			<div style="overflow-x: auto;">
				<table style="width: 100%; border-collapse: collapse;">
					<thead>
						<tr style="background: #f7fafc;">
							<th style="padding: 12px 16px; text-align: left; font-size: 12px; font-weight: 600; color: #4a5568; text-transform: uppercase;">Timestamp</th>
							<th style="padding: 12px 16px; text-align: left; font-size: 12px; font-weight: 600; color: #4a5568; text-transform: uppercase;">Level</th>
							<th style="padding: 12px 16px; text-align: left; font-size: 12px; font-weight: 600; color: #4a5568; text-transform: uppercase;">Message</th>
							<th style="padding: 12px 16px; text-align: left; font-size: 12px; font-weight: 600; color: #4a5568; text-transform: uppercase;">Parsed</th>
						</tr>
					</thead>
					<tbody>
						{#each logs as log}
							<tr style="border-bottom: 1px solid #e2e8f0; cursor: pointer;" on:click={() => toggleExpand(log)}>
								<td style="padding: 12px 16px; font-size: 13px; color: #4a5568;">{new Date(log.timestamp).toLocaleString()}</td>
								<td style="padding: 12px 16px;">
									<span style="padding: 2px 8px; border-radius: 4px; font-size: 11px; font-weight: 600; color: white; background: {getLevelColor(log.level)}">{log.level}</span>
								</td>
								<td style="padding: 12px 16px; font-size: 13px; color: #2d3748; max-width: 500px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap;">{log.message}</td>
								<td style="padding: 12px 16px;">
									{#if log.parse_success}
										<span style="color: #38a169; font-size: 12px;">✓ Parsed</span>
									{:else}
										<span style="color: #e53e3e; font-size: 12px;">✗ Failed</span>
									{/if}
								</td>
							</tr>
							{#if expandedLog?.id === log.id}
								<tr>
									<td colspan="4" style="padding: 16px; background: #f7fafc; border-bottom: 1px solid #e2e8f0;">
										<pre style="white-space: pre-wrap; font-size: 12px; color: #2d3748; margin: 0;">{log.message}</pre>
										{#if log.parsed_fields}
											<div style="margin-top: 12px; padding-top: 12px; border-top: 1px solid #e2e8f0;">
												<strong style="font-size: 12px;">Parsed Fields:</strong>
												<pre style="white-space: pre-wrap; font-size: 11px; color: #4a5568; margin-top: 8px;">{JSON.stringify(log.parsed_fields, null, 2)}</pre>
											</div>
										{/if}
									</td>
								</tr>
							{/if}
						{/each}
					</tbody>
				</table>
			</div>
			<div style="padding: 16px; display: flex; justify-content: space-between; align-items: center; border-top: 1px solid #e2e8f0;">
				<span style="font-size: 13px; color: #718096;">Showing {logs.length} of {total} logs</span>
				<div style="display: flex; gap: 8px;">
					<button on:click={() => { if (page > 1) { page--; searchLogs(); }}} disabled={page <= 1} style="padding: 6px 12px; border: 1px solid #e2e8f0; background: white; border-radius: 4px; cursor: pointer;">Previous</button>
					<span style="padding: 6px 12px; font-size: 13px;">Page {page}</span>
					<button on:click={() => { page++; searchLogs(); }} style="padding: 6px 12px; border: 1px solid #e2e8f0; background: white; border-radius: 4px; cursor: pointer;">Next</button>
				</div>
			</div>
		{/if}
	</div>
</div>

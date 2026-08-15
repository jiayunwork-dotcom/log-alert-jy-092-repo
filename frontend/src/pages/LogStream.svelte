<script>
	import { onMount, onDestroy } from 'svelte';
	
	let logs = [];
	let applications = [];
	let applicationId = '';
	let filterLevel = '';
	let paused = false;
	let buffer = [];
	let ws = null;
	let maxLogs = 1000;

	async function loadApplications() {
		try {
			const res = await fetch('/api/applications');
			applications = await res.json();
		} catch (e) {
			console.error(e);
		}
	}

	function connect() {
		if (!applicationId) return;
		
		if (ws) ws.close();
		
		const url = `/ws/log-stream?application_id=${applicationId}${filterLevel ? '&level=' + filterLevel : ''}`;
		ws = new WebSocket(url);
		
		ws.onmessage = (event) => {
			const log = JSON.parse(event.data);
			if (paused) {
				buffer.push(log);
			} else {
				logs = [log, ...logs].slice(0, maxLogs);
			}
		};
	}

	function togglePause() {
		if (paused) {
			logs = [...buffer, ...logs].slice(0, maxLogs);
			buffer = [];
		}
		paused = !paused;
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
	});

	onDestroy(() => {
		if (ws) ws.close();
	});

	$: if (applicationId) {
		connect();
	}
</script>

<div>
	<h1 style="font-size: 28px; margin-bottom: 20px; color: #1a202c;">Live Log Stream</h1>
	
	<div style="background: white; padding: 20px; border-radius: 8px; box-shadow: 0 2px 4px rgba(0,0,0,0.1); margin-bottom: 20px;">
		<div style="display: flex; gap: 10px; align-items: center; flex-wrap: wrap;">
			<select bind:value={applicationId} style="padding: 10px 15px; border: 1px solid #e2e8f0; border-radius: 6px; font-size: 14px; min-width: 200px;">
				<option value="">Select Application</option>
				{#each applications as app}
					<option value={app.id}>{app.name}</option>
				{/each}
			</select>
			<select bind:value={filterLevel} style="padding: 10px 15px; border: 1px solid #e2e8f0; border-radius: 6px; font-size: 14px; min-width: 120px;">
				<option value="">All Levels</option>
				<option value="ERROR">ERROR</option>
				<option value="WARN">WARN</option>
				<option value="INFO">INFO</option>
				<option value="DEBUG">DEBUG</option>
			</select>
			<button on:click={togglePause} style="padding: 10px 20px; background: {paused ? '#38a169' : '#dd6b20'}; color: white; border: none; border-radius: 6px; cursor: pointer; font-size: 14px;">
				{paused ? '▶ Resume' : '⏸ Pause'}
			</button>
			{#if paused && buffer.length > 0}
				<span style="font-size: 13px; color: #d69e2e;">{buffer.length} logs buffered</span>
			{/if}
		</div>
	</div>

	<div style="background: #1a202c; border-radius: 8px; padding: 16px; font-family: 'SFMono-Regular', Consolas, monospace; height: calc(100vh - 200px); overflow-y: auto;">
		{#if !applicationId}
			<div style="color: #718096; text-align: center; padding: 40px;">Select an application to start streaming</div>
		{:else if logs.length === 0}
			<div style="color: #718096; text-align: center; padding: 40px;">Waiting for logs...</div>
		{:else}
			{#each logs as log, i}
				<div style="padding: 4px 0; border-bottom: 1px solid #2d3748; font-size: 12px; line-height: 1.4;">
					<span style="color: #718096;">{new Date(log.timestamp || Date.now()).toLocaleTimeString()}</span>
					<span style="margin-left: 8px; padding: 1px 6px; border-radius: 3px; color: white; background: {getLevelColor(log.level)}">{log.level || 'INFO'}</span>
					<span style="margin-left: 8px; color: #e2e8f0; white-space: pre-wrap;">{log.message}</span>
				</div>
			{/each}
		{/if}
	</div>
</div>

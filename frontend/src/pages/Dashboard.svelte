<script>
	import { onMount } from 'svelte';
	
	let stats = {
		today_alerts: 0,
		total_logs: 0,
		severity_stats: {}
	};

	async function loadStats() {
		try {
			const res = await fetch('/api/dashboard/stats');
			stats = await res.json();
		} catch (e) {
			console.error(e);
		}
	}

	onMount(() => {
		loadStats();
	});
</script>

<div>
	<h1 style="font-size: 28px; margin-bottom: 30px; color: #1a202c;">Dashboard</h1>
	
	<div style="display: grid; grid-template-columns: repeat(3, 1fr); gap: 20px; margin-bottom: 30px;">
		<div style="background: white; padding: 24px; border-radius: 8px; box-shadow: 0 2px 4px rgba(0,0,0,0.1);">
			<div style="font-size: 14px; color: #718096; margin-bottom: 8px;">Today's Alerts</div>
			<div style="font-size: 36px; font-weight: bold; color: #e53e3e;">{stats.today_alerts}</div>
		</div>
		<div style="background: white; padding: 24px; border-radius: 8px; box-shadow: 0 2px 4px rgba(0,0,0,0.1);">
			<div style="font-size: 14px; color: #718096; margin-bottom: 8px;">Total Logs</div>
			<div style="font-size: 36px; font-weight: bold; color: #3182ce;">{stats.total_logs.toLocaleString()}</div>
		</div>
		<div style="background: white; padding: 24px; border-radius: 8px; box-shadow: 0 2px 4px rgba(0,0,0,0.1);">
			<div style="font-size: 14px; color: #718096; margin-bottom: 8px;">Active Applications</div>
			<div style="font-size: 36px; font-weight: bold; color: #38a169;">-</div>
		</div>
	</div>

	<div style="background: white; padding: 24px; border-radius: 8px; box-shadow: 0 2px 4px rgba(0,0,0,0.1);">
		<h2 style="font-size: 18px; margin-bottom: 20px; color: #2d3748;">Severity Distribution (Last 7 Days)</h2>
		<div style="display: flex; gap: 20px;">
			{#each Object.entries(stats.severity_stats) as [severity, count]}
				<div style="text-align: center; padding: 20px; background: #f7fafc; border-radius: 8px; min-width: 100px;">
					<div style="font-size: 24px; font-weight: bold; color: {severity === 'critical' ? '#e53e3e' : severity === 'error' ? '#dd6b20' : severity === 'warning' ? '#d69e2e' : '#3182ce'}">{count}</div>
					<div style="font-size: 12px; color: #718096; text-transform: capitalize;">{severity}</div>
				</div>
			{/each}
			{#if Object.keys(stats.severity_stats).length === 0}
				<div style="color: #718096;">No data available</div>
			{/if}
		</div>
	</div>
</div>

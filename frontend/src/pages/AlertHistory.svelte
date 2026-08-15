<script>
	import { onMount } from 'svelte';
	
	let history = [];

	async function loadHistory() {
		try {
			const res = await fetch('/api/alert-history');
			history = await res.json();
		} catch (e) {
			console.error(e);
		}
	}

	async function acknowledge(id) {
		await fetch(`/api/alert-history/${id}/acknowledge`, { method: 'PUT' });
		loadHistory();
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
		loadHistory();
	});
</script>

<div>
	<h1 style="font-size: 28px; margin-bottom: 20px; color: #1a202c;">Alert History</h1>
	
	<div style="background: white; border-radius: 8px; box-shadow: 0 2px 4px rgba(0,0,0,0.1); overflow: hidden;">
		{#if history.length === 0}
			<div style="padding: 40px; text-align: center; color: #718096;">No alert history available</div>
		{:else}
			<table style="width: 100%; border-collapse: collapse;">
				<thead>
					<tr style="background: #f7fafc;">
						<th style="padding: 12px 16px; text-align: left; font-size: 12px; font-weight: 600; color: #4a5568;">Time</th>
						<th style="padding: 12px 16px; text-align: left; font-size: 12px; font-weight: 600; color: #4a5568;">Severity</th>
						<th style="padding: 12px 16px; text-align: left; font-size: 12px; font-weight: 600; color: #4a5568;">Message</th>
						<th style="padding: 12px 16px; text-align: left; font-size: 12px; font-weight: 600; color: #4a5568;">Status</th>
						<th style="padding: 12px 16px; text-align: left; font-size: 12px; font-weight: 600; color: #4a5568;">Actions</th>
					</tr>
				</thead>
				<tbody>
					{#each history as item}
						<tr style="border-bottom: 1px solid #e2e8f0; background: {item.is_upgrade ? '#fff5f5' : 'transparent'}">
							<td style="padding: 12px 16px; font-size: 13px; color: #4a5568;">{new Date(item.created_at).toLocaleString()}</td>
							<td style="padding: 12px 16px;">
								<span style="padding: 2px 8px; border-radius: 4px; font-size: 11px; font-weight: 600; color: white; background: {getSeverityColor(item.severity)}; text-transform: capitalize;">{item.severity}</span>
								{#if item.is_upgrade}
									<span style="margin-left: 6px; font-size: 11px; color: #e53e3e;">⬆ UPGRADE</span>
								{/if}
							</td>
							<td style="padding: 12px 16px; font-size: 13px; color: #2d3748;">{item.message}</td>
							<td style="padding: 12px 16px;">
								<span style="font-size: 12px; color: {item.acknowledged ? '#38a169' : '#d69e2e'};">
									{item.acknowledged ? '✓ Acknowledged' : '⏳ Pending'}
								</span>
							</td>
							<td style="padding: 12px 16px;">
								{#if !item.acknowledged}
									<button on:click={() => acknowledge(item.id)} style="padding: 6px 12px; background: #e2e8f0; border: none; border-radius: 4px; cursor: pointer; font-size: 12px;">Acknowledge</button>
								{/if}
							</td>
						</tr>
					{/each}
				</tbody>
			</table>
		{/if}
	</div>
</div>

<script>
	import { Link, useLocation } from 'svelte-routing';
	
	let location = useLocation();
	
	const navItems = [
		{ path: '/', label: 'Dashboard', icon: '📊' },
		{ path: '/logs/search', label: 'Log Search', icon: '🔍' },
		{ path: '/logs/stream', label: 'Live Stream', icon: '📡' },
		{ path: '/alerts/rules', label: 'Alert Rules', icon: '⚙️' },
		{ path: '/alerts/history', label: 'Alert History', icon: '📋' },
		{ path: '/applications', label: 'Applications', icon: '📦' },
	];
</script>

<nav class="sidebar">
	<div class="logo">Log Alert</div>
	<ul class="nav-list">
		{#each navItems as item}
			<li>
				<Link to={item.path} class:active={$location.pathname === item.path}>
					<span class="icon">{item.icon}</span>
					{item.label}
				</Link>
			</li>
		{/each}
	</ul>
</nav>

<style>
	.sidebar {
		position: fixed;
		left: 0;
		top: 0;
		width: 240px;
		height: 100vh;
		background: #1a1a2e;
		color: white;
		padding: 20px 0;
	}
	
	.logo {
		padding: 0 20px 30px;
		font-size: 20px;
		font-weight: bold;
		border-bottom: 1px solid #16213e;
	}
	
	.nav-list {
		list-style: none;
		margin-top: 20px;
		padding: 0;
	}
	
	.nav-list li :global(a) {
		display: block;
		padding: 12px 20px;
		color: #a0aec0;
		text-decoration: none;
		transition: all 0.2s;
	}
	
	.nav-list li :global(a:hover) {
		background: #16213e;
		color: white;
	}
	
	.nav-list li :global(a.active) {
		background: #16213e;
		color: #4299e1;
		border-left: 3px solid #4299e1;
	}
	
	.icon {
		margin-right: 10px;
	}
</style>

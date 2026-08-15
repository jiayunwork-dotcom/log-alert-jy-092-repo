<script>
	import { Router, Link, Route } from 'svelte-routing';
	import Dashboard from './pages/Dashboard.svelte';
	import LogSearch from './pages/LogSearch.svelte';
	import LogStream from './pages/LogStream.svelte';
	import AlertRules from './pages/AlertRules.svelte';
	import AlertHistory from './pages/AlertHistory.svelte';
	import Applications from './pages/Applications.svelte';
	import NavBar from './components/NavBar.svelte';
</script>

<Router>
	<div class="app-container">
		<NavBar />
		<main class="main-content">
			<Route path="/" component={Dashboard} />
			<Route path="/logs/search" component={LogSearch} />
			<Route path="/logs/stream" component={LogStream} />
			<Route path="/alerts/rules" component={AlertRules} />
			<Route path="/alerts/history" component={AlertHistory} />
			<Route path="/applications" component={Applications} />
		</main>
	</div>
</Router>

<style>
	.app-container {
		display: flex;
		min-height: 100vh;
	}
	
	.main-content {
		flex: 1;
		margin-left: 240px;
		padding: 24px;
	}
	
	:global(body) {
		margin: 0;
		padding: 0;
		font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, Oxygen, Ubuntu, sans-serif;
		background: #f5f7fa;
	}
</style>

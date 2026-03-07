<script lang="ts">
  import Router from 'svelte-spa-router';
  import Navigation from './components/Navigation.svelte';
  import { routes } from './routes';
  import './app.css';
</script>

<div class="min-h-screen bg-gray-100 dark:bg-gray-950 text-gray-900 dark:text-gray-100 font-sans">
  <Navigation />
  
  <main class="w-full">
    <Router {routes} />
  </main>
</div>

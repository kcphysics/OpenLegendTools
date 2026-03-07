<script lang="ts">
  import { onMount } from 'svelte';
  import { link, push } from 'svelte-spa-router';
  import { fetchCharacters } from '../lib/api';
  import type { Character } from '../stores/characterStore';

  export let params: { name: string };
  let characters: Character[] = [];
  let loading = true;
  let error = '';

  // Decode URI component in case the campaign name has spaces
  $: campaignName = decodeURIComponent(params.name);

  onMount(async () => {
    try {
      // Fetch all characters, then filter by campaign name
      // In a larger app, you'd add a '?campaign=' query param to the backend API,
      // but client-side filtering works fine for this scale.
      const allCharacters = await fetchCharacters();
      characters = allCharacters.filter(c => c.campaign === campaignName);
    } catch (e: any) {
      error = e.message;
    } finally {
      loading = false;
    }
  });
</script>

<div class="max-w-7xl mx-auto py-12 px-4 sm:px-6 lg:px-8 animate-fade-in-up">
  
  <div class="flex justify-between items-end border-b border-gray-200 dark:border-gray-700 pb-5 mb-8">
    <div>
      <h1 class="text-4xl font-extrabold text-transparent bg-clip-text bg-gradient-to-r from-blue-600 to-indigo-600 dark:from-blue-400 dark:to-indigo-400">
        Campaign: {campaignName}
      </h1>
      <p class="mt-2 text-lg text-gray-500 dark:text-gray-400">
        {characters.length} characters enlisted in this adventure.
      </p>
    </div>
    
    <div class="flex space-x-4">
      <button 
        on:click={() => push('/')}
        class="inline-flex items-center px-4 py-2 border border-blue-300 dark:border-blue-700 shadow-sm text-sm font-medium rounded-md text-blue-700 dark:text-blue-300 bg-blue-50 dark:bg-blue-900/30 hover:bg-blue-100 dark:hover:bg-blue-800 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500 transition-colors"
      >
        <svg class="-ml-1 mr-2 h-5 w-5 text-blue-500" xmlns="http://www.w3.org/2000/svg" viewBox="0 0 20 20" fill="currentColor" aria-hidden="true">
          <path fill-rule="evenodd" d="M9.707 16.707a1 1 0 01-1.414 0l-6-6a1 1 0 010-1.414l6-6a1 1 0 011.414 1.414L5.414 9H17a1 1 0 110 2H5.414l4.293 4.293a1 1 0 010 1.414z" clip-rule="evenodd" />
        </svg>
        All Characters
      </button>
      
      <button 
        on:click={() => push('/create')}
        class="inline-flex items-center px-4 py-2 border border-transparent shadow-sm text-sm font-medium rounded-md text-white bg-blue-600 hover:bg-blue-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500 transition-all hover:shadow-lg"
      >
        <svg class="-ml-1 mr-2 h-5 w-5" xmlns="http://www.w3.org/2000/svg" viewBox="0 0 20 20" fill="currentColor" aria-hidden="true">
          <path fill-rule="evenodd" d="M10 5a1 1 0 011 1v3h3a1 1 0 110 2h-3v3a1 1 0 11-2 0v-3H6a1 1 0 110-2h3V6a1 1 0 011-1z" clip-rule="evenodd" />
        </svg>
        New Character
      </button>
    </div>
  </div>

  {#if loading}
    <div class="flex justify-center my-12">
      <div class="animate-spin rounded-full h-12 w-12 border-t-2 border-b-2 border-blue-500"></div>
    </div>
  {:else if error}
    <div class="bg-red-100 border border-red-400 text-red-700 px-4 py-3 rounded">
      <p>Error loading campaign: {error}</p>
    </div>
  {:else if characters.length === 0}
    <div class="text-center py-16 bg-white dark:bg-gray-800 rounded-2xl shadow-sm border border-gray-200 dark:border-gray-700">
      <svg class="mx-auto h-12 w-12 text-gray-400" fill="none" viewBox="0 0 24 24" stroke="currentColor" aria-hidden="true">
        <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M17 20h5v-2a3 3 0 00-5.356-1.857M17 20H7m10 0v-2c0-.656-.126-1.283-.356-1.857M7 20H2v-2a3 3 0 015.356-1.857M7 20v-2c0-.656.126-1.283.356-1.857m0 0a5.002 5.002 0 019.288 0M15 7a3 3 0 11-6 0 3 3 0 016 0zm6 3a2 2 0 11-4 0 2 2 0 014 0zM7 10a2 2 0 11-4 0 2 2 0 014 0z" />
      </svg>
      <h3 class="mt-2 text-sm font-medium text-gray-900 dark:text-white">No characters found</h3>
      <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">Get started by creating a new character for this campaign.</p>
    </div>
  {:else}
    <div class="grid grid-cols-1 gap-6 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4">
      {#each characters as character}
        <a 
          href={`#/character/${character.id}`}
          class="bg-white dark:bg-gray-800 overflow-hidden shadow-sm rounded-xl border border-gray-200 dark:border-gray-700 hover:shadow-lg transition-all duration-200 hover:-translate-y-1 group"
        >
          <div class="bg-gradient-to-r from-blue-600 to-indigo-700 h-24 relative">
             <div class="absolute inset-0 bg-black opacity-10 group-hover:opacity-0 transition-opacity"></div>
          </div>
          <div class="px-6 py-5 -mt-10 relative">
            <div class="bg-white dark:bg-gray-900 w-16 h-16 rounded-full flex items-center justify-center text-blue-600 dark:text-blue-400 font-bold text-2xl shadow-md border-4 border-white dark:border-gray-800 mb-3">
              {character.name.charAt(0)}
            </div>
            <h3 class="text-xl font-bold text-gray-900 dark:text-white mb-1 group-hover:text-blue-600 dark:group-hover:text-blue-400 transition-colors truncate" title={character.name}>
              {character.name}
            </h3>
            <p class="text-sm font-medium text-gray-500 dark:text-gray-400 mb-4 truncate text-blue-600 dark:text-blue-400">
               {character.campaign}
            </p>
            <div class="border-t border-gray-100 dark:border-gray-700 pt-4 flex justify-between text-xs text-gray-500 dark:text-gray-400">
              <span class="flex items-center">
                <svg class="h-4 w-4 mr-1 text-amber-500" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M13 10V3L4 14h7v7l9-11h-7z" />
                </svg>
                Level {character.level}
              </span>
              <span class="truncate max-w-[100px]">By {character.player_name || 'Anonymous'}</span>
            </div>
          </div>
        </a>
      {/each}
    </div>
  {/if}
</div>

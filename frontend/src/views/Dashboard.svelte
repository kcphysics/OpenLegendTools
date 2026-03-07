<script lang="ts">
  import { onMount } from 'svelte';
  import { push } from 'svelte-spa-router';
  import { fetchCharacters, deleteCharacter } from '../lib/api';
  import type { Character } from '../stores/characterStore';

  let characters: Character[] = [];
  let loading = true;
  let error = '';

  const loadCharacters = async () => {
    loading = true;
    try {
      characters = await fetchCharacters();
    } catch (e: any) {
      error = e.message;
    } finally {
      loading = false;
    }
  };

  onMount(loadCharacters);

  const handleDelete = async (id: number) => {
    if (confirm('Are you sure you want to delete this character?')) {
      try {
        await deleteCharacter(id);
        await loadCharacters();
      } catch (e: any) {
        alert('Failed to delete character: ' + e.message);
      }
    }
  };
</script>

<div class="max-w-7xl mx-auto py-8 px-4 sm:px-6 lg:px-8">
  <div class="flex justify-between items-center mb-8">
    <h1 class="text-3xl font-bold text-gray-900 dark:text-white">Your Characters</h1>
    <button 
      on:click={() => push('/create')}
      class="bg-blue-600 hover:bg-blue-700 text-white font-bold py-2 px-4 rounded-lg shadow-md transition-colors"
    >
      Create New Character
    </button>
  </div>

  {#if loading}
    <div class="flex justify-center my-12">
      <div class="animate-spin rounded-full h-12 w-12 border-t-2 border-b-2 border-blue-500"></div>
    </div>
  {:else if error}
    <div class="bg-red-100 border border-red-400 text-red-700 px-4 py-3 rounded relative" role="alert">
      <strong class="font-bold">Error!</strong>
      <span class="block sm:inline"> {error}</span>
    </div>
  {:else if characters.length === 0}
    <div class="text-center py-16 bg-gray-50 dark:bg-gray-800 rounded-xl shadow-inner">
      <p class="text-xl text-gray-500 dark:text-gray-400 mb-4">You haven't created any characters yet.</p>
      <button 
        on:click={() => push('/create')}
        class="text-blue-600 hover:text-blue-800 dark:text-blue-400 font-semibold underline"
      >
        Click here to get started!
      </button>
    </div>
  {:else}
    <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
      {#each characters as char}
        <div class="bg-white dark:bg-gray-800 rounded-xl shadow-lg border border-gray-200 dark:border-gray-700 overflow-hidden hover:shadow-xl transition-shadow flex flex-col group">
          <div class="px-6 py-5 -mt-10 relative">
            <div class="bg-white dark:bg-gray-900 w-16 h-16 rounded-full flex items-center justify-center text-blue-600 dark:text-blue-400 font-bold text-2xl shadow-md border-4 border-white dark:border-gray-800 mb-3">
              {char.name.charAt(0)}
            </div>
            
            <a href={`#/character/${char.id}`}>
              <h3 class="text-xl font-bold text-gray-900 dark:text-white mb-1 group-hover:text-blue-600 dark:group-hover:text-blue-400 transition-colors truncate" title={char.name}>
                {char.name}
              </h3>
            </a>

            {#if char.campaign}
              <a 
                href={`#/campaign/${encodeURIComponent(char.campaign)}`}
                class="text-sm font-medium text-gray-500 dark:text-gray-400 mb-4 truncate text-blue-600 dark:text-blue-400 hover:text-indigo-500 dark:hover:text-indigo-300 font-semibold z-10 relative inline-block"
              >
                 {char.campaign}
              </a>
            {:else}
               <p class="text-sm font-medium text-gray-500 dark:text-gray-400 mb-4 truncate text-blue-600 dark:text-blue-400">
                 No Campaign
               </p>
            {/if}

            <div class="border-t border-gray-100 dark:border-gray-700 pt-4 flex justify-between text-xs text-gray-500 dark:text-gray-400">
              {char.description || 'No description provided.'}
            </div>
            
            <div class="flex gap-2 text-xs font-semibold mt-auto flex-wrap">
              <span class="px-2 py-1 bg-blue-100 text-blue-800 dark:bg-blue-900 dark:text-blue-200 rounded-full">Hit Points: {char.hitPoints || '?'}</span>
              <span class="px-2 py-1 bg-green-100 text-green-800 dark:bg-green-900 dark:text-green-200 rounded-full">{char.boons?.length || 0} Boons</span>
              <span class="px-2 py-1 bg-purple-100 text-purple-800 dark:bg-purple-900 dark:text-purple-200 rounded-full">{char.feats?.length || 0} Feats</span>
            </div>
          </div>
          <div class="px-6 py-4 bg-gray-50 dark:bg-gray-900/50 flex justify-between border-t border-gray-100 dark:border-gray-700">
            <button 
              on:click={() => push(`/character/${char.id}`)}
              class="text-blue-600 hover:text-blue-800 dark:text-blue-400 dark:hover:text-blue-300 font-medium"
            >
              View Sheet
            </button>
            <button 
              on:click={() => handleDelete(char.id!)}
              class="text-red-600 hover:text-red-800 dark:text-red-400 dark:hover:text-red-300 font-medium"
            >
              Delete
            </button>
          </div>
        </div>
      {/each}
    </div>
  {/if}
</div>
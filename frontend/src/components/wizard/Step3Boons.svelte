<script lang="ts">
  import { onMount } from 'svelte';
  import { characterDraft } from '../../stores/characterStore';
  import { fetchBoons } from '../../lib/api';
  import type { Boon } from '../../stores/characterStore';

  let allBoons: Boon[] = [];
  let loading = true;
  let error = '';
  let searchQuery = '';

  onMount(async () => {
    try {
      allBoons = await fetchBoons();
    } catch (e: any) {
      error = e.message;
    } finally {
      loading = false;
    }
  });

  $: filteredBoons = allBoons.filter(b => 
    b.name.toLowerCase().includes(searchQuery.toLowerCase()) || 
    b.description.toLowerCase().includes(searchQuery.toLowerCase())
  );

  const toggleBoon = (boon: Boon) => {
    const exists = $characterDraft.boons.find(b => b.id === boon.id);
    if (exists) {
      $characterDraft.boons = $characterDraft.boons.filter(b => b.id !== boon.id);
    } else {
      $characterDraft.boons = [...$characterDraft.boons, boon];
    }
  };

  const isSelected = (boonId: number) => {
    return $characterDraft.boons.some(b => b.id === boonId);
  };
</script>

<div class="space-y-8 animate-fade-in-up">
  <div>
    <h2 class="text-2xl font-bold leading-7 text-gray-900 dark:text-white sm:text-3xl sm:truncate">
      Boons
    </h2>
    <p class="mt-2 text-sm text-gray-500 dark:text-gray-400">
      Boons represent extraordinary abilities, magical effects, or intense focus.
    </p>
  </div>

  <div class="bg-blue-50 dark:bg-blue-900/20 p-4 rounded-xl border border-blue-100 dark:border-blue-900/50 flex justify-between items-center">
    <span class="font-semibold text-blue-800 dark:text-blue-300">Selected Boons</span>
    <span class="bg-blue-600 text-white font-black py-1 px-3 rounded-full">{$characterDraft.boons.length}</span>
  </div>

  <div class="relative">
    <input 
      type="text" 
      bind:value={searchQuery}
      placeholder="Search boons by name or description..."
      class="w-full pl-4 pr-10 py-3 rounded-lg border border-gray-300 dark:border-gray-600 dark:bg-gray-800 focus:ring-2 focus:ring-blue-500 focus:border-blue-500 transition-shadow shadow-sm"
    />
    <div class="absolute inset-y-0 right-0 pr-3 flex items-center pointer-events-none">
      <svg class="h-5 w-5 text-gray-400" xmlns="http://www.w3.org/2000/svg" viewBox="0 0 20 20" fill="currentColor">
        <path fill-rule="evenodd" d="M8 4a4 4 0 100 8 4 4 0 000-8zM2 8a6 6 0 1110.89 3.476l4.817 4.817a1 1 0 01-1.414 1.414l-4.816-4.816A6 6 0 012 8z" clip-rule="evenodd" />
      </svg>
    </div>
  </div>

  {#if loading}
    <div class="flex justify-center py-12">
      <div class="animate-spin rounded-full h-10 w-10 border-t-2 border-b-2 border-blue-500"></div>
    </div>
  {:else if error}
    <div class="text-red-500 p-4 bg-red-50 dark:bg-red-900/20 rounded-lg">Failed to load: {error}</div>
  {:else}
    <div class="grid grid-cols-1 md:grid-cols-2 gap-4 h-[500px] overflow-y-auto pr-2 pb-4">
      {#each filteredBoons as boon (boon.id)}
        <div 
          class="border rounded-xl p-5 cursor-pointer transition-all duration-200 {isSelected(boon.id) ? 'bg-blue-50 border-blue-400 dark:bg-blue-900/30 dark:border-blue-500 shadow-md transform scale-[1.02]' : 'bg-white dark:bg-gray-800 border-gray-200 dark:border-gray-700 hover:border-blue-300 dark:hover:border-blue-700 hover:shadow-sm'}"
          on:click={() => toggleBoon(boon)}
        >
          <div class="flex justify-between items-start mb-2">
            <h3 class="font-bold text-lg text-gray-900 dark:text-white">{boon.name}</h3>
            
            <div class={`w-6 h-6 rounded-full border flex items-center justify-center ${isSelected(boon.id) ? 'bg-blue-600 border-blue-600 text-white' : 'border-gray-300 dark:border-gray-600'}`}>
              {#if isSelected(boon.id)}
                <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M5 13l4 4L19 7"></path></svg>
              {/if}
            </div>
          </div>
          
          <div class="flex gap-2 flex-wrap mb-3">
             <span class="text-xs font-semibold bg-gray-100 dark:bg-gray-700 text-gray-600 dark:text-gray-300 px-2 py-1 rounded">Cost {boon.cost}</span>
             {#if boon.attribute_prerequisites}
                <span class="text-xs font-semibold bg-amber-100 dark:bg-amber-900/40 text-amber-800 dark:text-amber-300 px-2 py-1 rounded border border-amber-200 dark:border-amber-800">Req: {boon.attribute_prerequisites}</span>
             {/if}
          </div>

          <p class="text-sm text-gray-600 dark:text-gray-400 line-clamp-3 mb-3">{boon.description}</p>
          <div class="text-xs font-medium text-gray-700 dark:text-gray-300 mt-auto effect-content"><strong class="text-gray-900 dark:text-white">Effect:</strong> <span class="line-clamp-2">{@html boon.effect}</span></div>
        </div>
      {/each}
      
      {#if filteredBoons.length === 0}
        <div class="col-span-full py-12 text-center text-gray-500 dark:text-gray-400">
          No boons found matching "{searchQuery}"
        </div>
      {/if}
    </div>
  {/if}
</div>
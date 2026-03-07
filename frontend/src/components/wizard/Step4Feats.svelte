<script lang="ts">
  import { onMount } from 'svelte';
  import { characterDraft } from '../../stores/characterStore';
  import { fetchFeats } from '../../lib/api';
  import type { Feat } from '../../stores/characterStore';

  let allFeats: Feat[] = [];
  let loading = true;
  let error = '';
  let searchQuery = '';

  onMount(async () => {
    try {
      allFeats = await fetchFeats();
    } catch (e: any) {
      error = e.message;
    } finally {
      loading = false;
    }
  });

  $: filteredFeats = allFeats.filter(f => 
    f.name.toLowerCase().includes(searchQuery.toLowerCase()) || 
    f.description.toLowerCase().includes(searchQuery.toLowerCase())
  );

  const toggleFeat = (feat: Feat) => {
    const exists = $characterDraft.feats.find(f => f.id === feat.id);
    if (exists) {
      $characterDraft.feats = $characterDraft.feats.filter(f => f.id !== feat.id);
    } else {
      $characterDraft.feats = [...$characterDraft.feats, feat];
    }
  };

  const isSelected = (featId: number) => {
    return $characterDraft.feats.some(f => f.id === featId);
  };
</script>

<div class="space-y-8 animate-fade-in-up">
  <div>
    <h2 class="text-2xl font-bold leading-7 text-gray-900 dark:text-white sm:text-3xl sm:truncate">
      Feats
    </h2>
    <p class="mt-2 text-sm text-gray-500 dark:text-gray-400">
      Feats provide special exceptions to the core rules, allowing your character to specialize.
    </p>
  </div>

  <div class="bg-purple-50 dark:bg-purple-900/20 p-4 rounded-xl border border-purple-100 dark:border-purple-900/50 flex justify-between items-center">
    <span class="font-semibold text-purple-800 dark:text-purple-300">Selected Feats</span>
    <span class="bg-purple-600 text-white font-black py-1 px-3 rounded-full">{$characterDraft.feats.length}</span>
  </div>

  <div class="relative">
    <input 
      type="text" 
      bind:value={searchQuery}
      placeholder="Search feats by name or description..."
      class="w-full pl-4 pr-10 py-3 rounded-lg border border-gray-300 dark:border-gray-600 dark:bg-gray-800 focus:ring-2 focus:purple-500 focus:border-purple-500 transition-shadow shadow-sm"
    />
    <div class="absolute inset-y-0 right-0 pr-3 flex items-center pointer-events-none">
      <svg class="h-5 w-5 text-gray-400" xmlns="http://www.w3.org/2000/svg" viewBox="0 0 20 20" fill="currentColor">
        <path fill-rule="evenodd" d="M8 4a4 4 0 100 8 4 4 0 000-8zM2 8a6 6 0 1110.89 3.476l4.817 4.817a1 1 0 01-1.414 1.414l-4.816-4.816A6 6 0 012 8z" clip-rule="evenodd" />
      </svg>
    </div>
  </div>

  {#if loading}
    <div class="flex justify-center py-12">
      <div class="animate-spin rounded-full h-10 w-10 border-t-2 border-b-2 border-purple-500"></div>
    </div>
  {:else if error}
    <div class="text-red-500 p-4 bg-red-50 dark:bg-red-900/20 rounded-lg">Failed to load: {error}</div>
  {:else}
    <div class="grid grid-cols-1 md:grid-cols-2 gap-4 h-[500px] overflow-y-auto pr-2 pb-4">
      {#each filteredFeats as feat (feat.id)}
        <div 
          class="border rounded-xl p-5 cursor-pointer transition-all duration-200 flex flex-col {isSelected(feat.id) ? 'bg-purple-50 border-purple-400 dark:bg-purple-900/30 dark:border-purple-500 shadow-md transform scale-[1.02]' : 'bg-white dark:bg-gray-800 border-gray-200 dark:border-gray-700 hover:border-purple-300 dark:hover:border-purple-700 hover:shadow-sm'}"
          on:click={() => toggleFeat(feat)}
        >
          <div class="flex justify-between items-start mb-2">
            <h3 class="font-bold text-lg text-gray-900 dark:text-white">{feat.name}</h3>
            
            <div class={`flex-shrink-0 w-6 h-6 rounded-full border flex items-center justify-center ${isSelected(feat.id) ? 'bg-purple-600 border-purple-600 text-white' : 'border-gray-300 dark:border-gray-600'}`}>
              {#if isSelected(feat.id)}
                <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M5 13l4 4L19 7"></path></svg>
              {/if}
            </div>
          </div>
          
          <div class="flex gap-2 flex-wrap mb-3">
             <span class="text-xs font-semibold bg-gray-100 dark:bg-gray-700 text-gray-600 dark:text-gray-300 px-2 py-1 rounded">
                Cost {feat.cost.join(', ')}
             </span>
             {#if feat.prerequisites}
                <span class="text-xs font-semibold bg-amber-100 dark:bg-amber-900/40 text-amber-800 dark:text-amber-300 px-2 py-1 rounded border border-amber-200 dark:border-amber-800">
                  Req: {feat.prerequisites}
                </span>
             {/if}
          </div>

          <p class="text-sm text-gray-600 dark:text-gray-400 line-clamp-3 mb-3">{feat.description}</p>
          <div class="text-xs font-medium text-gray-700 dark:text-gray-300 mt-auto effect-content"><strong class="text-gray-900 dark:text-white">Effect:</strong> <span class="line-clamp-2">{@html feat.effect}</span></div>
        </div>
      {/each}
      
      {#if filteredFeats.length === 0}
        <div class="col-span-full py-12 text-center text-gray-500 dark:text-gray-400">
          No feats found matching "{searchQuery}"
        </div>
      {/if}
    </div>
  {/if}
</div>
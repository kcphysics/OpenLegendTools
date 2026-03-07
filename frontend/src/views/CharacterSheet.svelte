<script lang="ts">
  import { onMount } from 'svelte';
  import { pop } from 'svelte-spa-router';
  import { fetchCharacter } from '../lib/api';
  import type { Character } from '../stores/characterStore';

  export let params: { id: string };
  let character: Character | null = null;
  let loading = true;
  let error = '';

  onMount(async () => {
    try {
      character = await fetchCharacter(parseInt(params.id));
    } catch (e: any) {
      error = e.message;
    } finally {
      loading = false;
    }
  });

  const getModifier = (score: number) => {
    if (score === 0) return '+0';
    return `+${score}`;
  };
</script>

<div class="max-w-4xl mx-auto py-8 px-4 sm:px-6 lg:px-8">
  <button 
    on:click={() => pop()}
    class="mb-6 inline-flex items-center text-sm font-medium text-gray-500 hover:text-gray-700 dark:text-gray-400 dark:hover:text-gray-300"
  >
    <svg class="mr-2 h-5 w-5" xmlns="http://www.w3.org/2000/svg" viewBox="0 0 20 20" fill="currentColor">
      <path fill-rule="evenodd" d="M9.707 16.707a1 1 0 01-1.414 0l-6-6a1 1 0 010-1.414l6-6a1 1 0 011.414 1.414L5.414 9H17a1 1 0 110 2H5.414l4.293 4.293a1 1 0 010 1.414z" clip-rule="evenodd" />
    </svg>
    Back to Dashboard
  </button>

  {#if loading}
    <div class="flex justify-center my-12">
      <div class="animate-spin rounded-full h-12 w-12 border-t-2 border-b-2 border-blue-500"></div>
    </div>
  {:else if error}
    <div class="bg-red-100 border border-red-400 text-red-700 px-4 py-3 rounded">
      <p>Error loading character: {error}</p>
    </div>
  {:else if character}
    <div class="bg-white dark:bg-gray-800 shadow-xl rounded-2xl overflow-hidden border border-gray-200 dark:border-gray-700">
      
      <!-- Header -->
      <div class="bg-gradient-to-r from-blue-700 to-indigo-800 px-8 py-6 text-white">
        <div class="flex justify-between items-start">
          <div>
            <h1 class="text-4xl font-extrabold mb-2">{character.name}</h1>
            <div class="text-blue-200 text-lg flex items-center space-x-2">
              <span>Level {character.level} • </span>
              {#if character.campaign}
                <a href={`#/campaign/${encodeURIComponent(character.campaign)}`} class="hover:text-white transition-colors underline decoration-blue-400/50 hover:decoration-white">
                  {character.campaign}
                </a>
              {:else}
                <span>No Campaign</span>
              {/if}
            </div>
          </div>
          <div class="text-right">
            <span class="block text-sm text-blue-200 uppercase tracking-widest font-semibold mb-1">Player</span>
            <span class="text-xl">{character.player_name || 'Anonymous'}</span>
          </div>
        </div>
      </div>

      <div class="p-8 grid grid-cols-1 lg:grid-cols-3 gap-8">
        
        <!-- Defenses & HP -->
        <div class="lg:col-span-1 space-y-6">
          <div class="bg-red-50 dark:bg-red-900/20 p-6 rounded-xl border border-red-100 dark:border-red-900">
            <h3 class="text-lg font-bold text-red-800 dark:text-red-400 mb-2 uppercase tracking-wide">Hit Points</h3>
            <div class="text-5xl font-black text-red-600 dark:text-red-500">{2 * (character.fortitude + character.presence + character.will) + 10}</div>
          </div>

          <div class="bg-gray-50 dark:bg-gray-900 rounded-xl p-6 border border-gray-200 dark:border-gray-700">
            <h3 class="text-lg font-bold text-gray-800 dark:text-gray-300 mb-4 uppercase tracking-wide">Defenses</h3>
            <div class="space-y-4">
              <div class="flex justify-between items-center">
                <span class="font-medium text-gray-600 dark:text-gray-400">Guard</span>
                <span class="text-2xl font-bold bg-gray-200 dark:bg-gray-800 w-12 h-12 rounded-lg flex items-center justify-center">{10 + Math.max(character.might, character.agility)}</span>
              </div>
              <div class="flex justify-between items-center">
                <span class="font-medium text-gray-600 dark:text-gray-400">Toughness</span>
                <span class="text-2xl font-bold bg-gray-200 dark:bg-gray-800 w-12 h-12 rounded-lg flex items-center justify-center">{10 + Math.max(character.fortitude, character.will)}</span>
              </div>
              <div class="flex justify-between items-center">
                <span class="font-medium text-gray-600 dark:text-gray-400">Resolve</span>
                <span class="text-2xl font-bold bg-gray-200 dark:bg-gray-800 w-12 h-12 rounded-lg flex items-center justify-center">{10 + Math.max(character.presence, character.will)}</span>
              </div>
            </div>
          </div>
        </div>

        <!-- Attributes -->
        <div class="lg:col-span-2 space-y-8">
          
          <div>
            <h3 class="text-xl font-bold border-b border-gray-200 dark:border-gray-700 pb-2 mb-4">Physical Attributes</h3>
            <div class="grid grid-cols-3 gap-4">
              <div class="text-center p-3 rounded-lg bg-gray-50 dark:bg-gray-900 border border-gray-100 dark:border-gray-800">
                <div class="text-sm font-semibold text-gray-500 uppercase">Agility</div>
                <div class="text-2xl font-bold">{getModifier(character.agility)}</div>
              </div>
              <div class="text-center p-3 rounded-lg bg-gray-50 dark:bg-gray-900 border border-gray-100 dark:border-gray-800">
                <div class="text-sm font-semibold text-gray-500 uppercase">Fortitude</div>
                <div class="text-2xl font-bold">{getModifier(character.fortitude)}</div>
              </div>
              <div class="text-center p-3 rounded-lg bg-gray-50 dark:bg-gray-900 border border-gray-100 dark:border-gray-800">
                <div class="text-sm font-semibold text-gray-500 uppercase">Might</div>
                <div class="text-2xl font-bold">{getModifier(character.might)}</div>
              </div>
            </div>
          </div>

          <div>
             <h3 class="text-xl font-bold border-b border-gray-200 dark:border-gray-700 pb-2 mb-4">Mental Attributes</h3>
             <div class="grid grid-cols-4 gap-4">
              <div class="text-center p-3 rounded-lg bg-gray-50 dark:bg-gray-900 border border-gray-100 dark:border-gray-800">
                <div class="text-sm font-semibold text-gray-500 uppercase">Learning</div>
                <div class="text-xl font-bold">{getModifier(character.learning)}</div>
              </div>
              <div class="text-center p-3 rounded-lg bg-gray-50 dark:bg-gray-900 border border-gray-100 dark:border-gray-800">
                <div class="text-sm font-semibold text-gray-500 uppercase">Logic</div>
                <div class="text-xl font-bold">{getModifier(character.logic)}</div>
              </div>
              <div class="text-center p-3 rounded-lg bg-gray-50 dark:bg-gray-900 border border-gray-100 dark:border-gray-800">
                <div class="text-sm font-semibold text-gray-500 uppercase">Percept.</div>
                <div class="text-xl font-bold">{getModifier(character.perception)}</div>
              </div>
              <div class="text-center p-3 rounded-lg bg-gray-50 dark:bg-gray-900 border border-gray-100 dark:border-gray-800">
                <div class="text-sm font-semibold text-gray-500 uppercase">Will</div>
                <div class="text-xl font-bold">{getModifier(character.will)}</div>
              </div>
             </div>
          </div>

          <div>
            <h3 class="text-xl font-bold border-b border-gray-200 dark:border-gray-700 pb-2 mb-4">Social Attributes</h3>
            <div class="grid grid-cols-3 gap-4">
              <div class="text-center p-3 rounded-lg bg-gray-50 dark:bg-gray-900 border border-gray-100 dark:border-gray-800">
                <div class="text-sm font-semibold text-gray-500 uppercase">Deception</div>
                <div class="text-2xl font-bold">{getModifier(character.deception)}</div>
              </div>
              <div class="text-center p-3 rounded-lg bg-gray-50 dark:bg-gray-900 border border-gray-100 dark:border-gray-800">
                <div class="text-sm font-semibold text-gray-500 uppercase">Persuasion</div>
                <div class="text-2xl font-bold">{getModifier(character.persuasion)}</div>
              </div>
              <div class="text-center p-3 rounded-lg bg-gray-50 dark:bg-gray-900 border border-gray-100 dark:border-gray-800">
                <div class="text-sm font-semibold text-gray-500 uppercase">Presence</div>
                <div class="text-2xl font-bold">{getModifier(character.presence)}</div>
              </div>
            </div>
          </div>
          
          <div>
            <h3 class="text-xl font-bold border-b border-gray-200 dark:border-gray-700 pb-2 mb-4">Extraordinary Attributes</h3>
            <div class="grid grid-cols-4 lg:grid-cols-8 gap-2">
              {#each ['alteration', 'creation', 'energy', 'entropy', 'influence', 'movement', 'prescience', 'protection'] as attr}
                <div class="text-center p-2 rounded-lg bg-purple-50 dark:bg-purple-900/30 border border-purple-100 dark:border-purple-800/50">
                  <div class="text-xs font-semibold text-purple-600 dark:text-purple-400 uppercase truncate" title={attr}>{attr.substring(0,4)}</div>
                  <!-- @ts-ignore -->
                  <div class="text-lg font-bold">{getModifier(character[attr])}</div>
                </div>
              {/each}
            </div>
          </div>

        </div>
      </div>

      <!-- Perks & Flaws -->
      {#if character.perks && character.perks.length > 0 || character.flaws && character.flaws.length > 0}
        <div class="px-8 py-6 border-t border-gray-200 dark:border-gray-700 bg-gray-50 dark:bg-gray-900/50">
          <div class="grid grid-cols-1 md:grid-cols-2 gap-8">
            
            {#if character.perks && character.perks.length > 0}
              <div>
                <h3 class="text-xl font-bold text-gray-800 dark:text-gray-200 border-b border-gray-300 dark:border-gray-600 pb-2 mb-4 flex items-center">
                  <svg class="w-5 h-5 mr-2 text-blue-500" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M5 13l4 4L19 7"></path></svg>
                  Perks
                </h3>
                <ul class="space-y-3">
                  {#each character.perks as perk}
                    <li class="bg-white dark:bg-gray-800 p-3 rounded-lg border border-gray-200 dark:border-gray-700 shadow-sm text-sm text-gray-700 dark:text-gray-300">
                      {perk}
                    </li>
                  {/each}
                </ul>
              </div>
            {/if}

            {#if character.flaws && character.flaws.length > 0}
              <div>
                <h3 class="text-xl font-bold text-gray-800 dark:text-gray-200 border-b border-gray-300 dark:border-gray-600 pb-2 mb-4 flex items-center">
                  <svg class="w-5 h-5 mr-2 text-red-500" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12"></path></svg>
                  Flaws
                </h3>
                <ul class="space-y-3">
                  {#each character.flaws as flaw}
                    <li class="bg-white dark:bg-gray-800 p-3 rounded-lg border border-red-100 dark:border-red-900/30 shadow-sm text-sm text-gray-700 dark:text-gray-300">
                      {flaw}
                    </li>
                  {/each}
                </ul>
              </div>
            {/if}

          </div>
        </div>
      {/if}

    </div>
  {/if}
</div>
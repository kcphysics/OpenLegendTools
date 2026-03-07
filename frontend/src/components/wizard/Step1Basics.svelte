<script lang="ts">
  import { characterDraft } from '../../stores/characterStore';

  const addPerk = () => {
    $characterDraft.perks = [...$characterDraft.perks, ''];
  };

  const removePerk = (index: number) => {
    $characterDraft.perks = $characterDraft.perks.filter((_, i) => i !== index);
  };

  const addFlaw = () => {
    $characterDraft.flaws = [...$characterDraft.flaws, ''];
  };

  const removeFlaw = (index: number) => {
    $characterDraft.flaws = $characterDraft.flaws.filter((_, i) => i !== index);
  };
</script>

<div class="space-y-8 animate-fade-in-up">
  <div>
    <h2 class="text-2xl font-bold leading-7 text-gray-900 dark:text-white sm:text-3xl sm:truncate">
      Basic Information
    </h2>
    <p class="mt-2 text-sm text-gray-500 dark:text-gray-400">
      Let's start by giving your hero an identity.
    </p>
  </div>

  <div class="grid grid-cols-1 gap-y-6 gap-x-4 sm:grid-cols-6">
    
    <div class="sm:col-span-4">
      <label for="name" class="block text-sm font-medium text-gray-700 dark:text-gray-300">Character Name *</label>
      <div class="mt-1">
        <input 
          type="text" 
          name="name" 
          id="name" 
          bind:value={$characterDraft.name}
          class="shadow-sm focus:ring-blue-500 focus:border-blue-500 block w-full sm:text-sm border-gray-300 dark:border-gray-600 dark:bg-gray-700 dark:text-white rounded-md" 
          placeholder="Drok the Destroyer"
        >
      </div>
    </div>

    <div class="sm:col-span-3">
      <label for="player_name" class="block text-sm font-medium text-gray-700 dark:text-gray-300">Player Name</label>
      <div class="mt-1">
        <input 
          type="text" 
          name="player_name" 
          id="player_name" 
          bind:value={$characterDraft.player_name}
          class="shadow-sm focus:ring-blue-500 focus:border-blue-500 block w-full sm:text-sm border-gray-300 dark:border-gray-600 dark:bg-gray-700 dark:text-white rounded-md"
        >
      </div>
    </div>

    <div class="sm:col-span-3">
      <label for="campaign" class="block text-sm font-medium text-gray-700 dark:text-gray-300">Campaign</label>
      <div class="mt-1">
        <input 
          type="text" 
          name="campaign" 
          id="campaign" 
          bind:value={$characterDraft.campaign}
          class="shadow-sm focus:ring-blue-500 focus:border-blue-500 block w-full sm:text-sm border-gray-300 dark:border-gray-600 dark:bg-gray-700 dark:text-white rounded-md"
        >
      </div>
    </div>

    <div class="sm:col-span-6">
      <label for="description" class="block text-sm font-medium text-gray-700 dark:text-gray-300">Description / Backstory</label>
      <div class="mt-1">
        <textarea 
          id="description" 
          name="description" 
          rows="4" 
          bind:value={$characterDraft.description}
          class="shadow-sm focus:ring-blue-500 focus:border-blue-500 block w-full sm:text-sm border border-gray-300 dark:border-gray-600 dark:bg-gray-700 dark:text-white rounded-md"
        ></textarea>
      </div>
      <p class="mt-2 text-sm text-gray-500 dark:text-gray-400">Brief description of your character's appearance, personality, or history.</p>
    </div>

    <!-- Perks & Flaws Arrays -->
    <div class="sm:col-span-6 grid grid-cols-1 md:grid-cols-2 gap-6 pt-4 border-t border-gray-200 dark:border-gray-700">
      
      <!-- Perks -->
      <div>
        <div class="flex justify-between items-center mb-2">
          <label class="block text-sm font-medium text-gray-700 dark:text-gray-300">Perks</label>
          <button type="button" on:click={addPerk} class="text-xs bg-blue-100 text-blue-700 dark:bg-blue-900/40 dark:text-blue-300 px-2 py-1 rounded font-medium hover:bg-blue-200 dark:hover:bg-blue-800/60 transition-colors">
            + Add Perk
          </button>
        </div>
        <p class="text-xs text-gray-500 dark:text-gray-400 mb-3">Small advantages your character possesses (e.g. Wealthy, Companion, Title).</p>
        
        <div class="space-y-2">
          {#each $characterDraft.perks as perk, i}
            <div class="flex items-center space-x-2">
              <input 
                type="text" 
                bind:value={$characterDraft.perks[i]}
                placeholder="Perk Name & Details"
                class="shadow-sm focus:ring-blue-500 focus:border-blue-500 block w-full sm:text-sm border-gray-300 dark:border-gray-600 dark:bg-gray-700 dark:text-white rounded-md"
              />
              <button type="button" on:click={() => removePerk(i)} class="text-red-500 hover:text-red-700 p-1" title="Remove Perk">
                <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 7l-.867 12.142A2 2 0 0116.138 21H7.862a2 2 0 01-1.995-1.858L5 7m5 4v6m4-6v6m1-10V4a1 1 0 00-1-1h-4a1 1 0 00-1 1v3M4 7h16"></path></svg>
              </button>
            </div>
          {/each}
          {#if $characterDraft.perks.length === 0}
            <div class="text-sm text-gray-400 dark:text-gray-500 italic p-2 bg-gray-50 dark:bg-gray-800/50 rounded-md border border-dashed border-gray-200 dark:border-gray-700">No perks added.</div>
          {/if}
        </div>
      </div>

      <!-- Flaws -->
      <div>
        <div class="flex justify-between items-center mb-2">
          <label class="block text-sm font-medium text-gray-700 dark:text-gray-300">Flaws</label>
          <button type="button" on:click={addFlaw} class="text-xs bg-red-100 text-red-700 dark:bg-red-900/40 dark:text-red-300 px-2 py-1 rounded font-medium hover:bg-red-200 dark:hover:bg-red-800/60 transition-colors">
            + Add Flaw
          </button>
        </div>
        <p class="text-xs text-gray-500 dark:text-gray-400 mb-3">Drawbacks or hindrances that complicate your character's life (e.g. Phobia, Wanted, Blind).</p>
        
        <div class="space-y-2">
          {#each $characterDraft.flaws as flaw, i}
            <div class="flex items-center space-x-2">
              <input 
                type="text" 
                bind:value={$characterDraft.flaws[i]}
                placeholder="Flaw Name & Details"
                class="shadow-sm focus:ring-red-500 focus:border-red-500 block w-full sm:text-sm border-gray-300 dark:border-gray-600 dark:bg-gray-700 dark:text-white rounded-md"
              />
              <button type="button" on:click={() => removeFlaw(i)} class="text-red-500 hover:text-red-700 p-1" title="Remove Flaw">
                <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 7l-.867 12.142A2 2 0 0116.138 21H7.862a2 2 0 01-1.995-1.858L5 7m5 4v6m4-6v6m1-10V4a1 1 0 00-1-1h-4a1 1 0 00-1 1v3M4 7h16"></path></svg>
              </button>
            </div>
          {/each}
          {#if $characterDraft.flaws.length === 0}
            <div class="text-sm text-gray-400 dark:text-gray-500 italic p-2 bg-gray-50 dark:bg-gray-800/50 rounded-md border border-dashed border-gray-200 dark:border-gray-700">No flaws added.</div>
          {/if}
        </div>
      </div>

    </div>
  </div>
</div>
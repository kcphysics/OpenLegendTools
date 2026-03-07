<script lang="ts">
  import { characterDraft, resetDraft } from '../../stores/characterStore';

  type BuildMode = 'custom' | 'specialized' | 'well-rounded' | 'jack-of-all';
  let mode: BuildMode = 'custom';

  const MAX_POINTS = 40;

  // The cost in points to purchase a specific attribute score in Open Legend
  const attributeCosts: Record<number, number> = {
    0: 0,
    1: 1,
    2: 3,
    3: 6,
    4: 10,
    5: 15, // Max score at level 1
    6: 21,
    7: 28,
    8: 36,
    9: 45
  };

  const attributes = [
    { id: 'agility', name: 'Agility', group: 'Physical' },
    { id: 'fortitude', name: 'Fortitude', group: 'Physical' },
    { id: 'might', name: 'Might', group: 'Physical' },
    
    { id: 'learning', name: 'Learning', group: 'Mental' },
    { id: 'logic', name: 'Logic', group: 'Mental' },
    { id: 'perception', name: 'Perception', group: 'Mental' },
    { id: 'will', name: 'Will', group: 'Mental' },
    
    { id: 'deception', name: 'Deception', group: 'Social' },
    { id: 'persuasion', name: 'Persuasion', group: 'Social' },
    { id: 'presence', name: 'Presence', group: 'Social' },
    
    { id: 'alteration', name: 'Alteration', group: 'Extraordinary' },
    { id: 'creation', name: 'Creation', group: 'Extraordinary' },
    { id: 'energy', name: 'Energy', group: 'Extraordinary' },
    { id: 'entropy', name: 'Entropy', group: 'Extraordinary' },
    { id: 'influence', name: 'Influence', group: 'Extraordinary' },
    { id: 'movement', name: 'Movement', group: 'Extraordinary' },
    { id: 'prescience', name: 'Prescience', group: 'Extraordinary' },
    { id: 'protection', name: 'Protection', group: 'Extraordinary' },
  ];

  $: pointsSpent = attributes.reduce((total, attr) => {
    // @ts-ignore - dynamic indexing
    const score = $characterDraft[attr.id] || 0;
    return total + (attributeCosts[score] || 0);
  }, 0);

  $: pointsRemaining = MAX_POINTS - pointsSpent;

  // Track the custom distribution specifically for Point Buy switching
  // This allows players to swap back to custom without losing their work
  let customStats: Record<string, number> = {};

  const applyPrebuild = (preset: BuildMode) => {
    mode = preset;
    
    // Save current Custom state if they are moving away from it
    if (preset !== 'custom' && mode === 'custom') {
      attributes.forEach(a => {
        customStats[a.id] = ($characterDraft as any)[a.id];
      });
    }

    // Reset all attributes to 0
    attributes.forEach(a => {
      ($characterDraft as any)[a.id] = 0;
    });

    if (preset === 'specialized') {
      // 5, 4, 3, 2, 2, 2 (Total cost: 40)
      $characterDraft.might = 5;
      $characterDraft.fortitude = 4;
      $characterDraft.presence = 3;
      $characterDraft.agility = 2;
      $characterDraft.will = 2;
      $characterDraft.learning = 2;
    } else if (preset === 'well-rounded') {
      // 4, 4, 3, 3, 3, 1, 1 (Total cost: 40)
      $characterDraft.agility = 4;
      $characterDraft.perception = 4;
      $characterDraft.might = 3;
      $characterDraft.fortitude = 3;
      $characterDraft.will = 3;
      $characterDraft.presence = 1;
      $characterDraft.logic = 1;
    } else if (preset === 'jack-of-all') {
      // 3, 3, 3, 3, 3, 2, 2, 2, 1 (Total cost: 40)
      $characterDraft.agility = 3;
      $characterDraft.perception = 3;
      $characterDraft.might = 3;
      $characterDraft.fortitude = 3;
      $characterDraft.will = 3;
      $characterDraft.learning = 2;
      $characterDraft.logic = 2;
      $characterDraft.deception = 2;
      $characterDraft.presence = 1;
    } else if (preset === 'custom') {
      // Restore the custom stats they had before
       attributes.forEach(a => {
        ($characterDraft as any)[a.id] = customStats[a.id] || 0;
      });
    }
  };

  const updateAttribute = (attrId: string, increment: boolean) => {
    if (mode !== 'custom') return; // Cannot edit points manually if using a preset
    
    // @ts-ignore
    let currentScore = $characterDraft[attrId] || 0;
    
    if (increment && currentScore < 5) { // Level 1 cap is 5
      const costOfNext = attributeCosts[currentScore + 1] - attributeCosts[currentScore];
      if (pointsRemaining >= costOfNext) {
        // @ts-ignore
        $characterDraft[attrId] = currentScore + 1;
      }
    } else if (!increment && currentScore > 0) {
      // @ts-ignore
      $characterDraft[attrId] = currentScore - 1;
    }
  };

  const getAttributeGroup = (groupName: string) => {
    return attributes.filter(a => a.group === groupName);
  };
</script>

<div class="space-y-8 animate-fade-in-up">
  <div class="flex flex-col sm:flex-row justify-between items-start sm:items-center bg-gray-50 dark:bg-gray-900 border border-gray-200 dark:border-gray-700 p-6 rounded-xl shadow-sm sticky top-0 z-10">
    <div>
      <h2 class="text-2xl font-bold leading-7 text-gray-900 dark:text-white sm:text-3xl sm:truncate">
        Attributes
      </h2>
      <p class="mt-2 text-sm text-gray-500 dark:text-gray-400">
        Allocate up to 40 Points to define your character's capabilities.
      </p>
    </div>
    
    <div class="mt-4 sm:mt-0 flex flex-col items-center justify-center bg-white dark:bg-gray-800 px-6 py-3 rounded-lg border-2 border-blue-500 shadow-sm">
      <span class="text-xs font-bold text-gray-500 uppercase tracking-wider mb-1">Points Remaining</span>
      <span class="text-3xl font-black {pointsRemaining === 0 ? 'text-green-500' : 'text-blue-600 dark:text-blue-400'}">
        {mode === 'custom' ? pointsRemaining : '0'}
      </span>
    </div>
  </div>

  <!-- Build Method Selector -->
  <div class="bg-white dark:bg-gray-800 border border-gray-200 dark:border-gray-700 p-6 rounded-xl shadow-sm">
    <h3 class="text-lg font-bold text-gray-900 dark:text-white mb-4">Choose Generation Method</h3>
    <div class="grid grid-cols-1 md:grid-cols-4 gap-4">
      
      <button 
        type="button" 
        class="border-2 rounded-lg p-4 text-left transition-all {mode === 'custom' ? 'border-blue-500 bg-blue-50 dark:bg-blue-900/30' : 'border-gray-200 dark:border-gray-700 hover:border-blue-300 dark:hover:border-blue-700'}"
        on:click={() => applyPrebuild('custom')}
      >
        <div class="font-bold text-gray-900 dark:text-white flex items-center justify-between">
          Point Buy
          {#if mode === 'custom'}
            <svg class="w-5 h-5 text-blue-600" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M5 13l4 4L19 7"></path></svg>
          {/if}
        </div>
        <p class="text-sm text-gray-500 dark:text-gray-400 mt-2">Spend 40 points to customize scores.</p>
      </button>

      <button 
        type="button" 
        class="border-2 rounded-lg p-4 text-left transition-all {mode === 'specialized' ? 'border-blue-500 bg-blue-50 dark:bg-blue-900/30' : 'border-gray-200 dark:border-gray-700 hover:border-blue-300 dark:hover:border-blue-700'}"
        on:click={() => applyPrebuild('specialized')}
      >
        <div class="font-bold text-gray-900 dark:text-white flex items-center justify-between">
          Specialized Hero
          {#if mode === 'specialized'}
            <svg class="w-5 h-5 text-blue-600" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M5 13l4 4L19 7"></path></svg>
          {/if}
        </div>
        <p class="text-sm font-mono text-gray-600 dark:text-gray-300 mt-2">5, 4, 3, 2, 2, 2</p>
      </button>

      <button 
        type="button" 
        class="border-2 rounded-lg p-4 text-left transition-all {mode === 'well-rounded' ? 'border-blue-500 bg-blue-50 dark:bg-blue-900/30' : 'border-gray-200 dark:border-gray-700 hover:border-blue-300 dark:hover:border-blue-700'}"
        on:click={() => applyPrebuild('well-rounded')}
      >
        <div class="font-bold text-gray-900 dark:text-white flex items-center justify-between">
          Well-Rounded
          {#if mode === 'well-rounded'}
            <svg class="w-5 h-5 text-blue-600" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M5 13l4 4L19 7"></path></svg>
          {/if}
        </div>
        <p class="text-sm font-mono text-gray-600 dark:text-gray-300 mt-2">4, 4, 3, 3, 3, 1, 1</p>
      </button>

      <button 
        type="button" 
        class="border-2 rounded-lg p-4 text-left transition-all {mode === 'jack-of-all' ? 'border-blue-500 bg-blue-50 dark:bg-blue-900/30' : 'border-gray-200 dark:border-gray-700 hover:border-blue-300 dark:hover:border-blue-700'}"
        on:click={() => applyPrebuild('jack-of-all')}
      >
        <div class="font-bold text-gray-900 dark:text-white flex items-center justify-between">
          Jack of All Trades
          {#if mode === 'jack-of-all'}
            <svg class="w-5 h-5 text-blue-600" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M5 13l4 4L19 7"></path></svg>
          {/if}
        </div>
        <p class="text-sm font-mono text-gray-600 dark:text-gray-300 mt-2">3, 3, 3, 3, 3, 2, 2, 2, 1</p>
      </button>

    </div>
  </div>

  <div class="space-y-10 {mode !== 'custom' ? 'opacity-70 pointer-events-none' : ''}">
    {#each ['Physical', 'Mental', 'Social', 'Extraordinary'] as group}
      <section>
        <h3 class="text-xl font-bold text-gray-800 dark:text-gray-200 border-b border-gray-200 dark:border-gray-700 pb-2 mb-4">
          {group} Attributes
        </h3>
        <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-4">
          
          {#each getAttributeGroup(group) as attr}
            <div class="bg-white dark:bg-gray-800 border border-gray-200 dark:border-gray-700 rounded-lg p-4 flex flex-col justify-between shadow-sm transition-shadow hover:shadow-md">
              <div class="flex justify-between items-center mb-3">
                <span class="font-semibold text-gray-700 dark:text-gray-300">{attr.name}</span>
                <!-- @ts-ignore -->
                <span class="text-2xl font-black {$characterDraft[attr.id] > 0 ? 'text-blue-600 dark:text-blue-400' : 'text-gray-400'}">
                  <!-- @ts-ignore -->
                  {$characterDraft[attr.id] || 0}
                </span>
              </div>
              
              <div class="flex justify-between mt-auto space-x-2">
                <button 
                  on:click={() => updateAttribute(attr.id, false)}
                  disabled={$characterDraft[attr.id as keyof typeof $characterDraft] === 0}
                  class="flex-1 bg-red-100 hover:bg-red-200 text-red-700 dark:bg-red-900/40 dark:hover:bg-red-800/60 dark:text-red-300 font-bold py-1 px-2 rounded disabled:opacity-30 transition-colors"
                >
                  -
                </button>
                <div class="flex-1 text-center py-1 text-xs text-gray-500 flex flex-col justify-center">
                   <!-- @ts-ignore -->
                   Cost: {attributeCosts[($characterDraft[attr.id] || 0) + 1] - attributeCosts[$characterDraft[attr.id] || 0] || 'Max'}
                </div>
                <button 
                  on:click={() => updateAttribute(attr.id, true)}
                  disabled={($characterDraft[attr.id as keyof typeof $characterDraft] as number) >= 5 || pointsRemaining < (attributeCosts[($characterDraft[attr.id as keyof typeof $characterDraft] as number) + 1] - attributeCosts[($characterDraft[attr.id as keyof typeof $characterDraft] as number)])}
                  class="flex-1 bg-green-100 hover:bg-green-200 text-green-700 dark:bg-green-900/40 dark:hover:bg-green-800/60 dark:text-green-300 font-bold py-1 px-2 rounded disabled:opacity-30 transition-colors"
                >
                  +
                </button>
              </div>
            </div>
          {/each}

        </div>
      </section>
    {/each}
  </div>
</div>
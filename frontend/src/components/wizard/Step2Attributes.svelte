<script lang="ts">
  import { characterDraft } from '../../stores/characterStore';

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

  const updateAttribute = (attrId: string, increment: boolean) => {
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
        {pointsRemaining}
      </span>
    </div>
  </div>

  <div class="space-y-10">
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
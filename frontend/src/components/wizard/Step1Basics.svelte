<script lang="ts">
  import { characterDraft } from '../../stores/characterStore';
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
  </div>
</div>
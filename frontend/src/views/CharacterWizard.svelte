<script lang="ts">
  import { onMount } from 'svelte';
  import { push } from 'svelte-spa-router';
  import { characterDraft, resetDraft } from '../stores/characterStore';
  import { saveCharacter } from '../lib/api';

  import Step1Basics from '../components/wizard/Step1Basics.svelte';
  import Step2Attributes from '../components/wizard/Step2Attributes.svelte';
  import Step3Boons from '../components/wizard/Step3Boons.svelte';
  import Step4Feats from '../components/wizard/Step4Feats.svelte';

  let currentStep = 1;
  const totalSteps = 4;
  let saving = false;

  onMount(() => {
    resetDraft();
  });

  const nextStep = () => {
    if (currentStep < totalSteps) currentStep += 1;
  };

  const prevStep = () => {
    if (currentStep > 1) currentStep -= 1;
  };

  const finishWizard = async () => {
    try {
      saving = true;
      const savedChar = await saveCharacter($characterDraft);
      push(`/character/${savedChar.id}`);
    } catch (e) {
      alert('Failed to save character!');
      console.error(e);
      saving = false;
    }
  };

  const steps = [
    { num: 1, title: 'Basics' },
    { num: 2, title: 'Attributes' },
    { num: 3, title: 'Boons' },
    { num: 4, title: 'Feats & Finish' }
  ];
</script>

<div class="max-w-5xl mx-auto py-8 px-4 sm:px-6 lg:px-8">
  
  <div class="mb-8">
    <h1 class="text-3xl font-bold text-gray-900 dark:text-white mb-6">Create New Character</h1>
    
    <!-- Progress Bar Builder -->
    <nav aria-label="Progress">
      <ol role="list" class="flex items-center">
        {#each steps as step, index (step.num)}
          <li class="relative {$currentStep >= step.num ? 'pr-8 sm:pr-20' : 'pr-8 sm:pr-20'} {$currentStep === step.num ? '' : ''}">
            <div class="absolute inset-0 flex items-center" aria-hidden="true">
              <div class="h-1 w-full {step.num < currentStep ? 'bg-blue-600' : 'bg-gray-200 dark:bg-gray-700'}"></div>
            </div>
            <span class="relative flex h-8 w-8 items-center justify-center rounded-full {step.num <= currentStep ? 'bg-blue-600 hover:bg-blue-900' : 'bg-white dark:bg-gray-800 border-2 border-gray-300 dark:border-gray-600'}">
              {#if step.num < currentStep}
                 <svg class="h-5 w-5 text-white" viewBox="0 0 20 20" fill="currentColor" aria-hidden="true">
                    <path fill-rule="evenodd" d="M16.704 4.153a.75.75 0 01.143 1.052l-8 10.5a.75.75 0 01-1.127.075l-4.5-4.5a.75.75 0 011.06-1.06l3.894 3.893 7.48-9.817a.75.75 0 011.05-.143z" clip-rule="evenodd" />
                 </svg>
              {:else}
                 <span class="{step.num === currentStep ? 'text-white' : 'text-gray-500'} text-sm font-medium">{step.num}</span>
              {/if}
            </span>
          </li>
        {/each}
      </ol>
    </nav>
  </div>

  <div class="bg-white dark:bg-gray-800 shadow-xl rounded-2xl overflow-hidden border border-gray-200 dark:border-gray-700">
    <div class="p-8 min-h-[50vh]">
      {#if currentStep === 1}
        <Step1Basics />
      {:else if currentStep === 2}
        <Step2Attributes />
      {:else if currentStep === 3}
        <Step3Boons />
      {:else if currentStep === 4}
        <Step4Feats />
      {/if}
    </div>

    <!-- Wizard Footer Navigation -->
    <div class="px-8 py-5 bg-gray-50 dark:bg-gray-900/50 flex justify-between border-t border-gray-200 dark:border-gray-700">
      <button 
        on:click={prevStep}
        disabled={currentStep === 1}
        class="inline-flex items-center px-6 py-2 border border-gray-300 dark:border-gray-600 shadow-sm text-base font-medium rounded-md text-gray-700 dark:text-gray-200 bg-white dark:bg-gray-800 hover:bg-gray-100 dark:hover:bg-gray-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500 disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
      >
        Back
      </button>

      {#if currentStep < totalSteps}
        <button 
          on:click={nextStep}
          class="inline-flex items-center px-6 py-2 border border-transparent text-base font-medium rounded-md shadow-sm text-white bg-blue-600 hover:bg-blue-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500 transition-colors"
        >
          Next Step
        </button>
      {:else}
        <button 
          on:click={finishWizard}
          disabled={saving}
          class="inline-flex items-center px-8 py-2 border border-transparent text-base font-bold rounded-md shadow-lg text-white bg-green-600 hover:bg-green-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-green-500 disabled:opacity-50 transition-all"
        >
          {#if saving}
            <svg class="animate-spin -ml-1 mr-3 h-5 w-5 text-white" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
              <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
              <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
            </svg>
            Saving...
          {:else}
            Save Character
          {/if}
        </button>
      {/if}
    </div>
  </div>
</div>
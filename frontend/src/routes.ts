import Dashboard from './views/Dashboard.svelte';
import CharacterWizard from './views/CharacterWizard.svelte';
import CharacterSheet from './views/CharacterSheet.svelte';

export const routes = {
    '/': Dashboard,
    '/create': CharacterWizard,
    '/character/:id': CharacterSheet
};
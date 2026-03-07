import { writable, derived } from 'svelte/store';

export interface Boon {
    id: number;
    name: string;
    tags: string[];
    invocation_time: string;
    duration: string;
    description: string;
    effect: string;
    special: string;
    attribute_prerequisites: string;
    cost: number;
}

export interface Feat {
    id: number;
    name: string;
    cost: number[];
    description: string;
    prerequisites: string;
    effect: string;
    special: string;
}

export interface Character {
    id?: number;
    name: string;
    player_name: string;
    campaign: string;
    description: string;
    level: number;
    xp: number;

    perks: string[];
    flaws: string[];

    agility: number;
    fortitude: number;
    might: number;
    learning: number;
    logic: number;
    perception: number;
    will: number;
    deception: number;
    persuasion: number;
    presence: number;
    alteration: number;
    creation: number;
    energy: number;
    entropy: number;
    influence: number;
    movement: number;
    prescience: number;
    protection: number;

    boons: Boon[];
    feats: Feat[];
}

const defaultCharacter: Character = {
    name: '',
    player_name: '',
    campaign: '',
    description: '',
    level: 1,
    xp: 0,

    perks: [],
    flaws: [],

    agility: 0,
    fortitude: 0,
    might: 0,
    learning: 0,
    logic: 0,
    perception: 0,
    will: 0,
    deception: 0,
    persuasion: 0,
    presence: 0,
    alteration: 0,
    creation: 0,
    energy: 0,
    entropy: 0,
    influence: 0,
    movement: 0,
    prescience: 0,
    protection: 0,

    boons: [],
    feats: []
};

// Main store for the character being created in the wizard
export const characterDraft = writable<Character>(JSON.parse(JSON.stringify(defaultCharacter)));

// Action to reset the draft
export function resetDraft() {
    characterDraft.set(JSON.parse(JSON.stringify(defaultCharacter)));
}

// Derived store to calculate Hit Points
// Formula: 2 x (Fortitude + Presence + Will) + 10
export const hitPoints = derived(characterDraft, ($char) => {
    return 2 * ($char.fortitude + $char.presence + $char.will) + 10;
});

// Derived store to calculate Guard
// Formula: 10 + Might/Agility (whichever is higher) + Armor
export const guardDefense = derived(characterDraft, ($char) => {
    return 10 + Math.max($char.might, $char.agility);
});

// Derived store to calculate Toughness
// Formula: 10 + Fortitude/Will (whichever is higher) + Armor
export const toughnessDefense = derived(characterDraft, ($char) => {
    return 10 + Math.max($char.fortitude, $char.will);
});

// Derived store to calculate Resolve
// Formula: 10 + Presence/Will (whichever is higher) + Armor
export const resolveDefense = derived(characterDraft, ($char) => {
    return 10 + Math.max($char.presence, $char.will);
});
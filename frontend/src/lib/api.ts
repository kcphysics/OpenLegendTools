import type { Character, Boon, Feat } from '../stores/characterStore';

const API_BASE = import.meta.env.VITE_API_URL || 'http://localhost:8080';

export async function fetchCharacters(): Promise<Character[]> {
    const res = await fetch(`${API_BASE}/api/characters`);
    if (!res.ok) throw new Error('Failed to fetch characters');
    return res.json();
}

export async function fetchCharacter(id: number): Promise<Character> {
    const res = await fetch(`${API_BASE}/api/characters/${id}`);
    if (!res.ok) throw new Error('Failed to fetch character');
    return res.json();
}

export async function saveCharacter(char: Character): Promise<Character> {
    const url = char.id ? `${API_BASE}/api/characters/${char.id}` : `${API_BASE}/api/characters`;
    const method = char.id ? 'PUT' : 'POST';

    const res = await fetch(url, {
        method,
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(char)
    });

    if (!res.ok) throw new Error('Failed to save character');
    return res.json();
}

export async function deleteCharacter(id: number): Promise<void> {
    const res = await fetch(`${API_BASE}/api/characters/${id}`, {
        method: 'DELETE'
    });
    if (!res.ok) throw new Error('Failed to delete character');
}

export async function fetchBoons(): Promise<Boon[]> {
    const res = await fetch(`${API_BASE}/api/compendium/boons`);
    if (!res.ok) throw new Error('Failed to fetch boons');
    return res.json();
}

export async function fetchFeats(): Promise<Feat[]> {
    const res = await fetch(`${API_BASE}/api/compendium/feats`);
    if (!res.ok) throw new Error('Failed to fetch feats');
    return res.json();
}
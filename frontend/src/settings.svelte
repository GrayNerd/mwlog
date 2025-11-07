// Settings dialog component
import { onMount } from 'svelte'
import { settings } from './settings.json'

export let onMount;

let config = {
    title: 'Settings',
    // Add other default settings here
};

// Load settings from backend
async function loadSettings() {
    try {
        const response = await fetch('/api/settings');
        if (!response.ok) {
            throw new Error('Failed to load settings');
        }
        config = await response.json();
    } catch (error) {
        console.error('Error loading settings:', error);
    }
}

// Save settings to backend
async function saveSettings() {
    try {
        const response = await fetch('/api/settings', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify(config)
        });
        
        if (!response.ok) {
            throw new Error('Failed to save settings');
        }
        
        // Close the dialog after successful save
        window.close();
    } catch (error) {
        console.error('Error saving settings:', error);
    }
}

// OnMount lifecycle function
onMount(async () => {
    await loadSettings();
});

// Define the settings form
const settingsForm = {
    // Define form structure based on config
};

// Render the settings dialog

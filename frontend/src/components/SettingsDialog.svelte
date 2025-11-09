<script>
  export function closeSettings() {
    // Pass this up to parent if needed
  }
</script>

<div class="settings-dialog">
  <button on:click={closeSettings}>Close</button>
  
  <h2>Settings</h2>
  
  <div>
    <label>
      <input type="checkbox" bind:checked={/* some setting value */}>
      Enable debug mode
    </label>
  </div>
  
  <!-- Add more settings as needed -->
</div>

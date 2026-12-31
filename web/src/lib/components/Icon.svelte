<script>
	// Iconify-Web-Component registrieren (lädt Icons on-demand vom CDN).
	import 'iconify-icon'

	let { name = '', size = 24, title = '' } = $props()
</script>

{#if name && name.includes(':')}
	<!-- Iconify-Icon (prefix:name, z.B. mdi:netflix) -->
	<iconify-icon icon={name} width={size} height={size} title={title}></iconify-icon>
{:else if name}
	<!-- Emoji / Text-Fallback (bestehende Kategorien-Icons) -->
	<span class="emoji-icon" style="font-size: {size}px">{name}</span>
{/if}

<style>
	.emoji-icon {
		line-height: 1;
	}
</style>
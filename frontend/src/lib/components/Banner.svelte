<script lang="ts">
  import { bannerText, bannerFontSize } from '../banner';

  let { text = 'EXPOSED DOORS' }: { text?: string } = $props();

  const b = $derived(bannerText(text));
  let width = $state(0);
  const size = $derived(bannerFontSize(width, b.width, 20));
</script>

<div class="banner" bind:clientWidth={width}>
  <pre style="font-size:{size}px">{b.lines.join('\n')}</pre>
</div>

<style>
  .banner {
    width: 100%;
    overflow: hidden;
    margin: 4px 0 14px;
  }
  pre {
    margin: 0;
    font-family: var(--mono);
    line-height: 1.12;
    letter-spacing: 0;
    color: var(--text);
    user-select: none;
  }
</style>

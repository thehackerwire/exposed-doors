<script lang="ts">
  import Icon from './Icon.svelte';
  import { report, showConsole } from '../stores';

  let { onaction, selected = 'summary' }: { onaction: (action: string) => void; selected?: string } = $props();

  type Node = { id: string; label: string; icon: string; action: string; children?: Node[] };

  const tree = $derived.by<Node[]>(() => {
    const host = $report?.host.hostname ?? 'This host';
    return [
      {
        id: 'host',
        label: host,
        icon: 'monitor',
        action: 'goto:summary',
        children: [
          { id: 'summary', label: 'Summary', icon: 'file', action: 'goto:summary' },
          {
            id: 'network',
            label: 'Network',
            icon: 'network',
            action: 'toggle:network',
            children: [
              { id: 'interfaces', label: 'Interfaces', icon: 'network', action: 'goto:interfaces' },
              { id: 'ports', label: 'Listening Ports', icon: 'ports', action: 'goto:ports' },
            ],
          },
          {
            id: 'security',
            label: 'Security',
            icon: 'shield',
            action: 'toggle:security',
            children: [
              { id: 'firewall', label: 'Firewall', icon: 'shield', action: 'goto:firewall' },
              { id: 'shares', label: 'File Shares', icon: 'shares', action: 'goto:shares' },
            ],
          },
          {
            id: 'detection',
            label: 'Detection',
            icon: 'audit',
            action: 'toggle:detection',
            children: [
              { id: 'upnp', label: 'UPnP / SSDP', icon: 'upnp', action: 'goto:upnp' },
              { id: 'findings', label: 'Findings', icon: 'alert', action: 'goto:findings' },
            ],
          },
          { id: 'events', label: 'Events', icon: 'terminal', action: 'toggle:console' },
        ],
      },
    ];
  });

  const open = $state<Record<string, boolean>>({ host: true, network: true, security: true, detection: true });

  function click(node: Node) {
    if (node.action.startsWith('toggle:')) {
      const key = node.action.slice(7);
      if (key === 'console') {
        showConsole.update((v) => !v);
        return;
      }
      open[key] = !open[key];
      return;
    }
    onaction(node.action);
  }
</script>

<div class="sidebar" role="tree">
  {#each tree as root (root.id)}
    <div class="tree-item" class:selected={selected === root.id || selected === 'summary'} onclick={() => click(root)} onkeydown={(e) => (e.key === 'Enter' || e.key === ' ') && click(root)} role="treeitem" aria-selected={selected === root.id || selected === 'summary'} tabindex="0">
      <span class="tw">{open[root.id] ? '▼' : '▶'}</span>
      <Icon name={root.icon} size={15} />
      <span class="lbl">{root.label}</span>
    </div>
    {#if open[root.id] && root.children}
      {#each root.children as node (node.id)}
        {#if node.children}
          <div class="tree-item child" class:selected={selected === node.id} onclick={() => click(node)} onkeydown={(e) => (e.key === 'Enter' || e.key === ' ') && click(node)} role="treeitem" aria-selected={selected === node.id} tabindex="0">
            <span class="tw">{open[node.id] ? '▼' : '▶'}</span>
            <Icon name={node.icon} size={15} />
            <span class="lbl">{node.label}</span>
          </div>
          {#if open[node.id]}
            {#each node.children as leaf (leaf.id)}
              <div class="tree-item leaf" class:selected={selected === leaf.id} onclick={() => click(leaf)} onkeydown={(e) => (e.key === 'Enter' || e.key === ' ') && click(leaf)} role="treeitem" aria-selected={selected === leaf.id} tabindex="0">
                <span class="tw"></span>
                <Icon name={leaf.icon} size={14} />
                <span class="lbl">{leaf.label}</span>
              </div>
            {/each}
          {/if}
        {:else}
          <div class="tree-item child" class:selected={selected === node.id} class:console-on={node.id === 'events' && $showConsole} onclick={() => click(node)} onkeydown={(e) => (e.key === 'Enter' || e.key === ' ') && click(node)} role="treeitem" aria-selected={selected === node.id} tabindex="0">
            <span class="tw"></span>
            <Icon name={node.icon} size={15} />
            <span class="lbl">{node.label}</span>
          </div>
        {/if}
      {/each}
    {/if}
  {/each}
</div>

<style>
  .sidebar {
    background: var(--panel-bg);
    border: 1px solid var(--border);
    padding: 4px 0;
    overflow: auto;
    font-size: 13px;
    user-select: none;
  }
  .tree-item {
    display: flex;
    align-items: center;
    gap: 5px;
    padding: 3px 8px 3px 6px;
    cursor: pointer;
    white-space: nowrap;
    outline: none;
  }
  .tree-item :global(svg) {
    color: var(--accent);
    flex: none;
  }
  .tree-item.child {
    padding-left: 24px;
  }
  .tree-item.leaf {
    padding-left: 46px;
  }
  .tree-item:hover:not(.selected) {
    background: var(--hover);
  }
  .tree-item.selected {
    background: var(--selected-bg);
    color: var(--selected-text);
  }
  .tree-item.selected :global(svg),
  .tree-item.selected .tw {
    color: var(--selected-text);
  }
  .tw {
    width: 12px;
    font-size: 10px;
    color: var(--text);
    text-align: center;
    flex: none;
  }
  .lbl {
    overflow: hidden;
    text-overflow: ellipsis;
  }
  .console-on :global(svg) {
    color: var(--green);
  }
</style>

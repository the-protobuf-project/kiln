<script lang="ts">
  import type { Node } from "./graph.ts"
  import { type Box, HEAD, MAX_ROWS, ROW } from "./layout.ts"

  interface Props {
    node: Node
    box: Box
    /** The id of the selected box or row, when it is in this box. */
    selected?: string
    dim: boolean
    pick: (id: string) => void
  }
  let { node, box, selected, dim, pick }: Props = $props()

  const rows = $derived(node.rows.slice(0, MAX_ROWS))
  const more = $derived(node.rows.length - rows.length)
</script>

<!-- The rows are out of the tab order: the list and the details reach the same things with the keyboard. -->
<div
  class="card mono {node.role}"
  class:on={selected !== undefined}
  class:dim
  data-id={node.id}
  style:left="{box.x}px"
  style:top="{box.y}px"
  style:width="{box.w}px"
  style:--head="{HEAD - 3}px"
  style:--row="{ROW}px"
>
  <button type="button" tabindex="-1" class="head" title={node.full} onclick={() => pick(node.id)}>
    <span>{node.name}</span>
    {#if node.hint}<em>{node.hint}</em>{/if}
  </button>
  {#each rows as r (r.id)}
    <button
      type="button"
      tabindex="-1"
      class:on={r.id === selected}
      data-id={r.id}
      title={r.type ? `${r.name}: ${r.type}` : r.name}
      onclick={() => pick(r.id)}
    >
      <span>{r.name}</span>
      {#if r.type}<em>{r.type}</em>{/if}
      {#if r.tag}<i>{r.tag}</i>{/if}
    </button>
  {/each}
  {#if more > 0}
    <button type="button" tabindex="-1" onclick={() => pick(node.id)}><em>and {more} more</em></button>
  {/if}
</div>

<style>
  .card {
    --tone: var(--message);
    position: absolute;
    background: var(--ui-background);
    border: 1px solid var(--ui-border);
    border-top: 3px solid var(--tone);
    cursor: default;
    transition: opacity 0.12s;
  }
  .service {
    --tone: var(--service);
  }
  .resource {
    --tone: var(--resource);
  }
  .enum {
    --tone: var(--enum);
  }
  .envelope {
    border-style: solid dashed dashed;
  }
  .card.on {
    border-color: var(--tone);
    box-shadow: 0 0 0 1px var(--tone);
  }
  .card.dim {
    opacity: 0.3;
  }
  button {
    display: flex;
    align-items: center;
    gap: 8px;
    width: 100%;
    height: var(--row);
    padding: 0 10px;
    border: 0;
    background: none;
    color: inherit;
    font: inherit;
    font-size: 12px;
    text-align: start;
    white-space: nowrap;
    cursor: pointer;
  }
  button:hover {
    background: var(--ui-muted);
  }
  button.on {
    background: var(--ui-primary);
    color: var(--ui-primary-foreground);
  }
  .head {
    height: var(--head);
    border-bottom: 1px solid var(--ui-border);
    font-size: 13px;
    font-weight: 600;
  }
  span,
  em {
    overflow: hidden;
    text-overflow: ellipsis;
  }
  span:has(+ em) {
    flex: none;
    max-width: 62%;
  }
  em {
    color: var(--ui-muted-foreground);
    font-style: normal;
    font-weight: 400;
  }
  i {
    margin-inline-start: auto;
    padding: 0 4px;
    border: 1px solid var(--ui-border);
    color: var(--ui-muted-foreground);
    font-size: 10px;
    font-style: normal;
    line-height: 14px;
  }
  button.on em,
  button.on i {
    color: inherit;
  }
  @media (prefers-reduced-motion: reduce) {
    .card {
      transition: none;
    }
  }
</style>

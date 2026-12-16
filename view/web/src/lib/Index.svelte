<script lang="ts">
  import { Input } from "@ui-sdk/svelte/input"
  import { Listbox, ListboxGroup, ListboxGroupLabel, ListboxItem } from "@ui-sdk/svelte/listbox"
  import { Switch, SwitchThumb } from "@ui-sdk/svelte/switch"
  import { type Graph, matches, type Role, visible } from "./graph.ts"

  interface Props {
    graph: Graph
    /** The id of the selected box. */
    selected: string | null
    envelopes: boolean
    pick: (id: string | undefined) => void
  }
  let { graph, selected, envelopes = $bindable(), pick }: Props = $props()

  const names: [Role, string][] = [
    ["service", "Services"],
    ["resource", "Resources"],
    ["message", "Messages"],
    ["enum", "Enums"],
    ["envelope", "Requests and responses"],
  ]

  let query = $state("")
  let field = $state<HTMLElement>()
  // A search looks at everything, so it also finds what the graph hides.
  const found = $derived((query.trim() ? graph : visible(graph, envelopes)).nodes.filter((n) => matches(n, query)))
  const groups = $derived(
    names
      .map(([role, label]) => ({
        label,
        nodes: found.filter((n) => n.role === role).sort((a, b) => a.name.localeCompare(b.name)),
      }))
      .filter((g) => g.nodes.length > 0),
  )

  function onkeydown(e: KeyboardEvent) {
    if (e.key === "Escape") {
      query = ""
      pick(undefined)
    } else if (e.key === "/" && !(e.target as Element).closest("input")) {
      e.preventDefault()
      field?.querySelector("input")?.focus()
    }
  }
</script>

<svelte:window {onkeydown} />

<div class="index">
  <header bind:this={field}>
    <h1 class="mono">{graph.title}</h1>
    <Input
      type="search"
      aria-label="Search names and types"
      placeholder="Search (press /)"
      autocomplete="off"
      spellcheck="false"
      bind:value={query}
      onkeydown={(e: KeyboardEvent) => e.key === "Enter" && pick(groups[0]?.nodes[0]?.id)}
    />
  </header>
  <div class="list">
    {#if groups.length > 0}
      <Listbox
        aria-label="Declarations"
        activation="automatic"
        bind:value={() => selected, (id) => id && pick(String(id))}
      >
        {#each groups as group (group.label)}
          <ListboxGroup>
            <ListboxGroupLabel>{group.label}</ListboxGroupLabel>
            {#each group.nodes as n (n.id)}
              <ListboxItem value={n.id} label={n.name} title={n.full}>
                <span class="name mono">{n.name}</span>
                <small>{n.hint ?? n.rows.length}</small>
              </ListboxItem>
            {/each}
          </ListboxGroup>
        {/each}
      </Listbox>
    {:else}
      <p>{query ? "Nothing matches." : "These protos declare nothing."}</p>
    {/if}
  </div>
  <label>
    Show requests and responses
    <Switch bind:checked={envelopes}>
      <SwitchThumb />
    </Switch>
  </label>
</div>

<style>
  .index {
    display: flex;
    flex-direction: column;
    height: 100%;
  }
  header {
    padding: 14px 12px 12px;
    border-bottom: 1px solid var(--ui-border);
  }
  h1 {
    margin-bottom: 10px;
    font-size: 14px;
    font-weight: 600;
    overflow-wrap: anywhere;
  }
  header :global([data-slot="input"]) {
    width: 100%;
  }
  .list {
    flex: 1;
    min-height: 0;
    overflow-y: auto;
  }
  .list :global([data-slot="listbox"]) {
    width: auto;
    max-width: none;
    max-height: none;
    border: 0;
    overflow: visible;
  }
  .list :global([data-slot="listbox-group-label"]) {
    padding: 12px 8px 4px;
    color: var(--ui-muted-foreground);
    font-size: 12px;
    font-weight: 600;
  }
  .list :global([data-slot="listbox-item"][data-selected]) {
    background: var(--ui-primary);
    color: var(--ui-primary-foreground);
  }
  .list :global([data-selected] small) {
    color: inherit;
  }
  .name {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    font-size: 12.5px;
  }
  small {
    margin-inline-start: auto;
    color: var(--ui-muted-foreground);
    white-space: nowrap;
  }
  p {
    padding: 14px;
    color: var(--ui-muted-foreground);
  }
  label {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 10px;
    padding: 10px 12px;
    border-top: 1px solid var(--ui-border);
    cursor: pointer;
  }
</style>

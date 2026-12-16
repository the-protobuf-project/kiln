<script lang="ts">
  import { replaceState } from "$app/navigation"
  import { Resizable, ResizableHandle, ResizablePanel } from "@ui-sdk/svelte/resizable"
  import Details from "../lib/Details.svelte"
  import { byId, type Graph, visible } from "../lib/graph.ts"
  import Index from "../lib/Index.svelte"
  import Stage from "../lib/Stage.svelte"

  const text = document.getElementById("graph")?.textContent ?? ""
  // Under "vite dev" nothing has filled the page in.
  const graph: Graph = text.startsWith("{{") ? { title: "No graph", nodes: [], edges: [] } : JSON.parse(text)
  const ids = byId(graph)

  let envelopes = $state(false)
  let id = $state<string>()
  const found = $derived(id === undefined ? undefined : ids.get(id))
  const shown = $derived(visible(graph, envelopes))
  // Hiding requests and responses lets go of one that is selected.
  const selected = $derived(found && (envelopes || found.node.role !== "envelope") ? found : undefined)
  const count = (role: string) => graph.nodes.filter((n) => n.role === role).length

  // The address holds the selection, so a link opens the page at it.
  const prefix = "#/?at="
  function read() {
    select(location.hash.startsWith(prefix) ? decodeURIComponent(location.hash.slice(prefix.length)) : undefined)
  }
  function select(next: string | undefined) {
    if (next !== undefined && ids.get(next)?.node.role === "envelope") envelopes = true
    id = next
  }
  function pick(next: string | undefined) {
    select(next)
    replaceState(next === undefined ? "#/" : prefix + encodeURIComponent(next), {})
  }
  read()
</script>

<svelte:window onhashchange={read} />

<Resizable>
  <ResizablePanel defaultSize="260px" minSize="180px" maxSize="480px">
    <Index {graph} bind:envelopes {pick} selected={selected?.node.id ?? null} />
  </ResizablePanel>
  <ResizableHandle aria-label="Resize the list" />
  <ResizablePanel minSize="240px">
    <Stage graph={shown} {selected} {envelopes} {pick} />
  </ResizablePanel>
  <ResizableHandle aria-label="Resize the details" />
  <ResizablePanel defaultSize="360px" minSize="240px" maxSize="720px">
    {#if selected}
      <Details found={selected} {pick} />
    {:else}
      <div class="empty">
        <p>Select a box or a row to see its facts, its source and where each answer came from.</p>
        <ul class="mono">
          <li style:--tone="var(--service)">{count("service")} services</li>
          <li style:--tone="var(--resource)">{count("resource")} resources</li>
          <li style:--tone="var(--message)">{count("message")} messages</li>
          <li style:--tone="var(--enum)">{count("enum")} enums</li>
        </ul>
      </div>
    {/if}
  </ResizablePanel>
</Resizable>

<style>
  .empty {
    padding: 16px;
    color: var(--ui-muted-foreground);
  }
  ul {
    margin: 16px 0 0;
    padding: 0;
    list-style: none;
    color: var(--ui-foreground);
    font-size: 12px;
  }
  li {
    padding: 4px 0;
  }
  li::before {
    display: inline-block;
    width: 18px;
    height: 3px;
    margin-inline-end: 10px;
    background: var(--tone);
    vertical-align: middle;
    content: "";
  }
</style>

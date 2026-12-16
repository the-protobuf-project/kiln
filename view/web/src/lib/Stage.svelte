<script lang="ts">
  import { Toolbar, ToolbarButton } from "@ui-sdk/svelte/toolbar"
  import { untrack } from "svelte"
  import { Camera } from "./camera.svelte.ts"
  import Card from "./Card.svelte"
  import { type Edge, type Found, type Graph, neighbours, touches } from "./graph.ts"
  import { lane, layout } from "./layout.ts"
  import { route } from "./lines.ts"

  interface Props {
    graph: Graph
    selected: Found | undefined
    envelopes: boolean
    pick: (id: string | undefined) => void
  }
  let { graph, selected, envelopes, pick }: Props = $props()

  const camera = new Camera()
  const places = $derived(layout(graph))
  const near = $derived(selected && neighbours(graph, selected))
  const lines = $derived.by(() => {
    const rows = new Map(graph.nodes.map((n) => [n.id, n.rows.length]))
    return graph.edges.flatMap((edge) => {
      const from = places.boxes.get(edge.from)
      const to = places.boxes.get(edge.to)
      if (!from || !to) return []
      return { edge, d: route(edge, rows.get(edge.from) ?? 0, from, to, places.lanes.get(lane(edge.from, edge.to)) ?? []) }
    })
  })

  const name = (e: Edge) => `${e.kind} ${e.row} ${e.from} ${e.to}`

  // Fit a new layout once the stage has a size, then follow the selection.
  let fitted: typeof places | undefined
  $effect(() => {
    const now = places
    const box = selected && now.boxes.get(selected.node.id)
    if (camera.width === 0) return
    untrack(() => {
      if (fitted !== now) camera.fit(now)
      fitted = now
      if (box) camera.show(box)
    })
  })

  const down = new Map<number, { x: number; y: number }>()
  let moved = 0
  let moving = $state(false)
  let stage: HTMLElement

  function point(e: { clientX: number; clientY: number }) {
    const at = stage.getBoundingClientRect()
    return { x: e.clientX - at.left, y: e.clientY - at.top }
  }
  function onpointerdown(e: PointerEvent) {
    if ((e.target as Element).closest(".card, [data-slot='toolbar']")) return
    if (down.size === 0) moved = 0
    down.set(e.pointerId, point(e))
    stage.setPointerCapture(e.pointerId)
    moving = true
  }
  function onpointermove(e: PointerEvent) {
    const from = down.get(e.pointerId)
    if (!from) return
    const to = point(e)
    const other = [...down].find(([id]) => id !== e.pointerId)?.[1]
    if (other) {
      const was = Math.hypot(from.x - other.x, from.y - other.y)
      const is = Math.hypot(to.x - other.x, to.y - other.y)
      if (was > 0) camera.zoom(is / was, (to.x + other.x) / 2, (to.y + other.y) / 2)
    } else {
      camera.pan(to.x - from.x, to.y - from.y)
    }
    moved += Math.hypot(to.x - from.x, to.y - from.y)
    down.set(e.pointerId, to)
  }
  function onpointerup(e: PointerEvent) {
    if (!down.delete(e.pointerId) || down.size > 0) return
    moving = false
    if (e.type === "pointerup" && moved < 4) pick(undefined)
  }
  function onwheel(e: WheelEvent) {
    e.preventDefault()
    const at = point(e)
    if (e.ctrlKey || e.metaKey) camera.zoom(Math.exp(-e.deltaY / 200), at.x, at.y)
    else camera.pan(-e.deltaX, -e.deltaY)
  }
</script>

<main
  class="stage"
  class:moving
  aria-label="Graph"
  bind:this={stage}
  bind:clientWidth={camera.width}
  bind:clientHeight={camera.height}
  {onpointerdown}
  {onpointermove}
  {onpointerup}
  onpointercancel={onpointerup}
  {onwheel}
>
  <div class="world" style:transform="translate({camera.x}px, {camera.y}px) scale({camera.scale})">
    <svg aria-hidden="true">
      <!-- The opacity is on the group, or lines that share a lane would add up to a bright one. -->
      <g class={selected ? "far" : "all"}>
        {#each lines as { edge, d } (name(edge))}
          <path {d} class={edge.kind} />
        {/each}
      </g>
      {#if selected}
        <g class="near">
          {#each lines.filter((l) => touches(l.edge, selected)) as { edge, d } (name(edge))}
            <path {d} class={edge.kind} />
          {/each}
        </g>
      {/if}
    </svg>
    {#each graph.nodes as node (node.id)}
      {@const box = places.boxes.get(node.id)}
      {#if box}
        <Card
          {node}
          {box}
          {pick}
          selected={selected?.node.id === node.id ? (selected.row ?? selected.node).id : undefined}
          dim={near !== undefined && !near.has(node.id)}
        />
      {/if}
    {/each}
  </div>
  <ul>
    <li class="acts">acts on, or returns</li>
    <li class="type">holds</li>
    <li class="reference">refers to</li>
    {#if envelopes}<li class="carries">request or response</li>{/if}
  </ul>
  <div class="tools">
    <Toolbar aria-label="Zoom">
      <ToolbarButton aria-label="Zoom out" onclick={() => camera.zoom(0.8)}>
        <svg viewBox="0 0 16 16" aria-hidden="true"><path d="M3 8h10" /></svg>
      </ToolbarButton>
      <ToolbarButton onclick={() => camera.fit(places)}>Fit</ToolbarButton>
      <ToolbarButton aria-label="Zoom in" onclick={() => camera.zoom(1.25)}>
        <svg viewBox="0 0 16 16" aria-hidden="true"><path d="M3 8h10M8 3v10" /></svg>
      </ToolbarButton>
    </Toolbar>
  </div>
</main>

<style>
  .stage {
    position: relative;
    height: 100%;
    overflow: hidden;
    background: var(--page);
    touch-action: none;
    cursor: grab;
  }
  .stage.moving {
    cursor: grabbing;
  }
  .world {
    position: absolute;
    inset: 0 auto auto 0;
    transform-origin: 0 0;
  }
  .world > svg {
    position: absolute;
    width: 1px;
    height: 1px;
    overflow: visible;
  }
  .world path {
    fill: none;
    stroke: var(--ui-input);
    stroke-width: 1.25;
  }
  .world .acts {
    stroke: var(--service);
  }
  .world .reference {
    stroke-dasharray: 5 4;
  }
  .world .carries {
    stroke-dasharray: 2 3;
  }
  .all {
    opacity: 0.75;
  }
  .far {
    opacity: 0.18;
  }
  .near path {
    stroke-width: 2;
  }
  ul {
    position: absolute;
    inset: auto auto 12px 12px;
    display: flex;
    flex-wrap: wrap;
    gap: 2px 16px;
    margin: 0;
    padding: 4px 8px;
    background: var(--page);
    color: var(--ui-muted-foreground);
    list-style: none;
    pointer-events: none;
  }
  li::before {
    display: inline-block;
    width: 20px;
    margin-inline-end: 6px;
    border-top: 2px solid var(--ui-input);
    vertical-align: middle;
    content: "";
  }
  li.acts::before {
    border-color: var(--service);
  }
  li.reference::before {
    border-top-style: dashed;
  }
  li.carries::before {
    border-top-style: dotted;
  }
  .tools {
    position: absolute;
    inset: auto 12px 12px auto;
    cursor: default;
  }
  .tools svg {
    width: 14px;
    fill: none;
    stroke: currentColor;
    stroke-width: 1.5;
  }
</style>

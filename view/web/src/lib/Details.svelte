<script lang="ts">
  import { Button } from "@ui-sdk/svelte/button"
  import { Tabs, TabsList, TabsPanel, TabsTab } from "@ui-sdk/svelte/tabs"
  import { type Found, unwrap } from "./graph.ts"

  interface Props {
    found: Found
    pick: (id: string | undefined) => void
  }
  let { found, pick }: Props = $props()

  const d = $derived(found.row ?? found.node)
  const rows = $derived(found.row ? [] : found.node.rows)
  const rowsName = $derived({ service: "Methods", enum: "Values" }[found.node.role as string] ?? "Fields")
  const type = $derived(found.row?.type && !d.props?.some((p) => p.name === "response") ? found.row.type : undefined)
  const tabs = $derived([
    ...(rows.length > 0 ? ["rows"] : []),
    ...(d.facts?.length ? ["facts"] : []),
    ...(d.source ? ["source"] : []),
  ])
  let wanted = $state<string | null>("rows")
  const tab = $derived(wanted && tabs.includes(wanted) ? wanted : (tabs[0] ?? null))
</script>

<div class="details">
  <div class="top">
    {#if found.row}
      <button type="button" class="up mono" onclick={() => pick(found.node.id)}>{found.node.name}</button>
    {/if}
    <h2 class="mono">{d.name}</h2>
    <p class="at mono">{d.at ?? d.full}</p>
    {#if d.comment}<p class="comment">{unwrap(d.comment)}</p>{/if}
    {#if type || d.props?.length}
      <dl class="mono">
        {#if type}<dt>type</dt><dd>{type}</dd>{/if}
        {#each d.props ?? [] as p (p.name + p.value)}<dt>{p.name}</dt><dd>{p.value}</dd>{/each}
      </dl>
    {/if}
  </div>
  {#if tabs.length > 0}
    <Tabs bind:value={() => tab, (v) => (wanted = v)}>
      <TabsList aria-label="About {d.name}">
        {#if tabs.includes("rows")}<TabsTab value="rows">{rowsName}</TabsTab>{/if}
        {#if tabs.includes("facts")}<TabsTab value="facts">Facts</TabsTab>{/if}
        {#if tabs.includes("source")}<TabsTab value="source">Source</TabsTab>{/if}
      </TabsList>
      {#if tabs.includes("rows")}
        <TabsPanel value="rows">
          <div class="rows mono">
            {#each rows as r (r.id)}
              <Button onclick={() => pick(r.id)}>
                <span>{r.name}</span>
                {#if r.type}<em>{r.type}</em>{/if}
                {#if r.tag}<i>{r.tag}</i>{/if}
              </Button>
            {/each}
          </div>
        </TabsPanel>
      {/if}
      {#if tabs.includes("facts")}
        <TabsPanel value="facts">
          {#each d.facts ?? [] as f (f.key)}
            <div class="fact mono">
              <div><span>{f.key}</span><b>{f.value || '""'}</b></div>
              <small class:written={f.from === "overlay" || f.from === "annotation"}>
                {[f.from, f.rule, f.at].filter(Boolean).join(" · ")}
              </small>
              {#if f.reads?.length}<small>reads {f.reads.join(", ")}</small>{/if}
            </div>
          {/each}
        </TabsPanel>
      {/if}
      {#if tabs.includes("source")}
        <TabsPanel value="source"><pre>{d.source}</pre></TabsPanel>
      {/if}
    </Tabs>
  {/if}
</div>

<style>
  .details {
    height: 100%;
    overflow-y: auto;
  }
  .top {
    padding: 14px 16px;
  }
  h2 {
    font-size: 15px;
    font-weight: 600;
    overflow-wrap: anywhere;
  }
  .up {
    padding: 0;
    border: 0;
    background: none;
    color: var(--ui-ring);
    font-size: 12px;
    cursor: pointer;
  }
  .at {
    color: var(--ui-muted-foreground);
    font-size: 11px;
    overflow-wrap: anywhere;
  }
  .comment {
    margin-top: 12px;
    white-space: pre-line;
  }
  dl {
    display: grid;
    grid-template-columns: max-content 1fr;
    gap: 3px 14px;
    margin-top: 12px;
    font-size: 12px;
  }
  dt {
    color: var(--ui-muted-foreground);
  }
  dd {
    overflow-wrap: anywhere;
  }
  .details :global([data-slot="tabs"]) {
    gap: 0;
    max-width: none;
  }
  .details :global([data-slot="tabs-list"]) {
    padding-inline: 4px;
  }
  .details :global([data-slot="tabs-panel"]) {
    padding: 8px 16px 24px;
  }
  .rows :global([data-slot="button"]) {
    justify-content: flex-start;
    width: calc(100% + 16px);
    height: auto;
    min-height: 28px;
    margin-inline: -8px;
    padding: 2px 8px;
    border-color: transparent;
    font-size: 12px;
    font-weight: 400;
    text-align: start;
    white-space: normal;
  }
  em {
    color: var(--ui-muted-foreground);
    font-style: normal;
    overflow-wrap: anywhere;
  }
  i {
    flex: none;
    margin-inline-start: auto;
    padding: 0 4px;
    border: 1px solid var(--ui-border);
    color: var(--ui-muted-foreground);
    font-size: 10px;
    font-style: normal;
  }
  .fact {
    padding: 8px 0;
    font-size: 12px;
  }
  .fact + .fact {
    border-top: 1px solid var(--ui-border);
  }
  .fact div {
    display: flex;
    flex-wrap: wrap;
    gap: 0 12px;
  }
  b {
    margin-inline-start: auto;
    font-weight: 600;
    overflow-wrap: anywhere;
  }
  small {
    display: block;
    color: var(--ui-muted-foreground);
    font-size: 11px;
    overflow-wrap: anywhere;
  }
  small.written {
    color: var(--ui-ring);
  }
  pre {
    overflow-x: auto;
    font-size: 11.5px;
    line-height: 1.55;
    tab-size: 2;
  }
</style>

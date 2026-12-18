# Web UI

`openstash serve` includes a browser UI for everything in your store:

```bash
openstash serve      # then open http://127.0.0.1:8080
```

Pick a spec in the sidebar, then switch between its four views.

## Explore

Search a spec's endpoints or schemas, filter by method or path prefix, and open one operation to see its parameters, request body and responses. Choose how many levels of `$ref`s to inline.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="images/ui-explore-dark.webp">
  <img alt="Explore view for the Cursor API: search results for agent, with POST /v1/agents open showing its request body fields" src="images/ui-explore-light.webp">
</picture>

Keyboard: <kbd>/</kbd> focuses the search box, <kbd>↑</kbd>/<kbd>↓</kbd> move through the results.

## Reference

A docs-style view of one version: an overview with its servers, operations grouped by tag, and every model (schema). Filter the sidebar to jump to an operation or model.

## API

**API** in the top bar opens the server's own HTTP API in the same Reference view, from the contract it serves at `/openapi.json` (or `/openapi.yaml`). Download either from there.

To track the API across upgrades like any other spec, stash it:

```bash
openstash add openstash --from http://localhost:8080/openapi.json
```

Its `info.version` follows the openstash release, so **Pull latest** adds a version after you upgrade.

## Timeline

Every stored version of a spec, oldest to newest, with how many endpoints and schemas were added, removed or changed at each step. Pick a step to walk through each change as a line diff, unified or side by side. Or compare any two versions directly.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="images/ui-timeline-dark.webp">
  <img alt="Timeline view for gitea: three stored versions with change counts per step, and a line diff showing that 28.1.0 renamed the pattern query parameter of GET /admin/unadopted to query" src="images/ui-timeline-light.webp">
</picture>

Changes count when an operation's parameters, request body, responses, security or deprecation differ, including changes that only happened in a shared definition it references. Changes that only touch `x-*` vendor extensions (generator metadata, for example) are listed separately, after the real ones.

Keyboard: <kbd>j</kbd>/<kbd>k</kbd> next and previous change, <kbd>[</kbd>/<kbd>]</kbd> older and newer step.

To grow a timeline, press **Pull latest** in a spec's header: the server re-fetches its source and adds it as a new version when its `info.version` changed (otherwise it tells you the spec is up to date). Or add another version under the same key, from the CLI or with **+ Add** in the UI:

```bash
openstash add gitea --from https://gitea.example/swagger.v1.json --version 1.23.0
```

## Graph

How endpoints and schemas connect: an endpoint links to every schema it uses (parameters, request body, responses, including through shared components), and a schema links to the schemas it references. Pick two versions and the graph colors what was added, removed or changed, so a changed schema shows every endpoint that depends on it.

- **Changes** (the default) shows only what changed, plus what those nodes use and what uses them. **Everything** shows the whole spec.
- Toggle added, removed and changed, endpoints and schemas. Changes that only touch `x-*` vendor extensions are hidden unless you include them.
- Click a node to list what it uses and what uses it, with links to its diff in the timeline and to Explore. Double-click (or **Focus here**) to show just its neighborhood, one or two hops out.
- **Play** steps through every pair of consecutive versions, oldest first, at 1, 2 or 4 seconds a step. The selection and focus carry over, so you can follow one schema or endpoint through its history. <kbd>[</kbd> and <kbd>]</kbd> (or the arrows beside Play) move one step at a time.
- Drag to pan, scroll to zoom, <kbd>Esc</kbd> to clear the selection, then the focus.

With a single stored version, the graph shows its dependencies without change colors.

## Options

- `--addr` sets the listen address (default `127.0.0.1:8080`).
- `--no-ui` serves the [HTTP API](serve-api.md) only.
- The UI and API are on the same server, so everything in the UI is also available as JSON. See [HTTP API](serve-api.md).
- Running it somewhere other than your own machine? Read the [security notes](serve-api.md#security-notes) first: there's no authentication.

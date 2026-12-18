import { useMemo } from "react";
import { api } from "../lib/api";
import { buildReference } from "../lib/oas";
import { href, type Route } from "../lib/route";
import { useAsync } from "../lib/useAsync";
import { ReferenceView } from "./Reference";

type ApiRoute = Extract<Route, { name: "api" }>;

const GUIDE = "https://github.com/MiguelAPerez/openstash/blob/main/docs/serve-api.md";

/** This server's own HTTP API, from the contract it serves at /openapi.json. */
export function ApiReference({ route }: { route: ApiRoute }) {
  const doc = useAsync((signal) => api.selfSpec(signal), []);
  const model = useMemo(() => (doc.data ? buildReference(doc.data) : null), [doc.data]);

  return (
    <>
      <header className="spec-header">
        <div className="spec-title-row">
          <h1>openstash API</h1>
          {model?.version && <span className="tag mono">v{model.version}</span>}
        </div>
        <div className="meta-row">
          <span>
            The HTTP API of this server. Everything the UI shows comes from it, so agents and scripts can use it too.
          </span>
        </div>
        <nav className="tabs" aria-label="API links">
          <span className="spacer" />
          <a className="btn btn-small" href={GUIDE} target="_blank" rel="noopener noreferrer">
            Guide
          </a>
          <a className="btn btn-small" href="/openapi.json" download="openstash-openapi.json">
            Download JSON
          </a>
          <a className="btn btn-small" href="/openapi.yaml" download="openstash-openapi.yaml">
            Download YAML
          </a>
        </nav>
      </header>
      {doc.status === "loading" && <div className="skeleton">Loading the openstash API…</div>}
      {doc.status === "error" && <p className="notice">{doc.error.message}</p>}
      {model && <ReferenceView model={model} query={route.query} link={href.api} />}
    </>
  );
}

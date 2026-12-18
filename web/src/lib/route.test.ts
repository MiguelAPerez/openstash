import { describe, expect, it } from "vitest";
import { href, parseHash } from "./route";

describe("parseHash", () => {
  it("routes #/api to this server's own API, keeping the reference query", () => {
    const r = parseHash(href.api({ tag: "Meta", op: "get-/health" }));
    expect(r.name).toBe("api");
    if (r.name !== "api") return;
    expect(r.query.get("tag")).toBe("Meta");
    expect(r.query.get("op")).toBe("get-/health");
  });

  it("still routes stored specs and rejects unknown paths", () => {
    expect(parseHash(href.reference("gitea", "1.0.0")).name).toBe("reference");
    expect(parseHash("#/api/extra").name).toBe("notFound");
    expect(parseHash("#/").name).toBe("home");
  });
});

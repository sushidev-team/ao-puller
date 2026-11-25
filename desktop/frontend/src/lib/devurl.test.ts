import { describe, it, expect } from "vitest";
import { devUrlLabel, previewServerOrigin } from "./devurl";

describe("devUrlLabel", () => {
  it("drops the scheme and a trailing slash", () => {
    expect(devUrlLabel("http://127.0.0.1:8001")).toBe("127.0.0.1:8001");
    expect(devUrlLabel("https://nori-app.test/")).toBe("nori-app.test");
    expect(devUrlLabel("http://localhost:5175/")).toBe("localhost:5175");
  });

  // The chip has to match what the pane printed or it stops being verifiable at
  // a glance — so the host is never "helpfully" rewritten, and a path is part of
  // the address the tool advertised.
  it("keeps the host and the path exactly", () => {
    expect(devUrlLabel("http://127.0.0.1:8000/admin")).toBe("127.0.0.1:8000/admin");
  });

  it("never renders an empty chip", () => {
    expect(devUrlLabel("http://")).toBe("http://");
  });
});

import { forwardedPageURL } from "./devurl";

describe("forwardedPageURL", () => {
  const forwards = [{ url: "http://192.168.20.3:39273", from: "127.0.0.1:8000" }];
  it("keeps the page path on the forwarded address, treating localhost as loopback", () => {
    expect(forwardedPageURL("http://localhost:8000/settings?tab=a#x", forwards)).toBe("http://192.168.20.3:39273/settings?tab=a#x");
  });
  it("has no address for a server that is not forwarded", () => {
    expect(forwardedPageURL("http://localhost:5175/", forwards)).toBeUndefined();
    expect(forwardedPageURL("http://localhost:8000/", [])).toBeUndefined();
    expect(forwardedPageURL("nonsense", forwards)).toBeUndefined();
  });
});

it("waits for an identifiable port change when a sidecar shares the app hostname", () => {
  const web = "http://localhost:20006", bundler = "http://localhost:5173", next = "http://localhost:20016";
  const group = (...urls: string[]) => ({ name: "web", label: "Web", urls });
  const previous = group(web, bundler);
  expect(previewServerOrigin(web, group(bundler), previous)).toBeUndefined();
  expect(previewServerOrigin(web, group(next, "http://localhost:5174"), previous)).toBeUndefined();
  expect(previewServerOrigin(web, group(bundler, next), previous)).toBe(next);
});

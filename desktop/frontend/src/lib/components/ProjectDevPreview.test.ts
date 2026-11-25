import { beforeEach, expect, it, vi } from "vitest";
import { cleanup, fireEvent, render, screen, waitFor } from "@testing-library/svelte";
import { ConfigService, ProjectGitService } from "@bindings/desktop";
import { nav } from "$lib/nav.svelte";
import { store, type SessionInfo } from "$lib/store.svelte";
import { preview } from "$lib/preview.svelte";
import ProjectDevPreview from "./ProjectDevPreview.svelte";

const project = "shop";
const root = "/code/shop";
const url = "http://localhost:8000";
const session = (patch: Partial<SessionInfo> = {}): SessionInfo => ({
  id: "server", project, worktree: root, devCommands: ["npm run dev"], ...patch,
} as SessionInfo);

beforeEach(() => {
  cleanup();
  vi.restoreAllMocks();
  store.sessions = [];
  preview.close();
  nav.openOverlay("dev-preview", project);
  vi.spyOn(ConfigService, "GetProject").mockResolvedValue({ path: root, devCommands: ["npm run dev"] } as never);
  vi.spyOn(ProjectGitService, "Snapshot").mockResolvedValue({
    path: root, branch: "trunk", refs: [{ name: "feature/cart" }, { name: "release" }],
    worktrees: [{ branch: "feature/cart", path: "/code/cart" }],
  } as never);
  vi.spyOn(store, "openManual").mockResolvedValue({ sessionId: "server" } as never);
  vi.spyOn(store, "dev").mockResolvedValue({ active: true } as never);
});

it("starts a shell in the main checkout, then previews only its reported address", async () => {
  render(ProjectDevPreview, { project });
  const start = screen.getByRole("button", { name: "Start and preview" });
  await waitFor(() => expect(start).toBeEnabled());
  await fireEvent.click(start);
  expect(store.openManual).toHaveBeenCalledExactlyOnceWith({ project, location: "main", branch: "", agent: false });
  expect(store.dev).toHaveBeenCalledExactlyOnceWith("server", true);
  expect(screen.getByRole("status")).toHaveTextContent("Waiting for the dev server");
  store.sessions = [session({ id: "other", devActive: true, devUrls: [url] })];
  await screen.findByRole("button", { name: "View session" });
  expect(preview.visible).toBe(false);
  store.sessions = [session({ devActive: true, devUrls: [url] })];
  await waitFor(() => expect(preview.visible).toBe(true));
  expect(preview.tabs[0].request).toMatchObject({ sessionId: "server", url });
  expect(nav.overlay).toBeNull();
});

it("reuses the running server when several sessions share the selected worktree", async () => {
  store.sessions = [session({ id: "idle", worktree: "/code/cart" }), session({ worktree: "/code/cart", devActive: true, devUrls: [url] })];
  render(ProjectDevPreview, { project });
  await screen.findByRole("option", { name: "feature/cart" });
  await fireEvent.change(screen.getByLabelText("Location"), { target: { value: "feature/cart" } });
  await fireEvent.click(screen.getByRole("button", { name: "Open preview" }));
  expect(store.openManual).not.toHaveBeenCalled();
  expect(store.dev).not.toHaveBeenCalled();
  expect(preview.sessionId).toBe("server");
});

it.each([
  ["release", { location: "worktree", branch: "release", existing: true }],
  ["feature/cart", { location: "checkout", path: "/code/cart", branch: "" }],
])("opens the selected branch %s without switching the main checkout", async (branch, target) => {
  render(ProjectDevPreview, { project });
  await screen.findByRole("option", { name: String(branch) });
  await fireEvent.change(screen.getByLabelText("Location"), { target: { value: branch } });
  await fireEvent.click(screen.getByRole("button", { name: "Start and preview" }));
  expect(store.openManual).toHaveBeenCalledExactlyOnceWith({ ...target, project, agent: false });
  expect(store.dev).toHaveBeenCalledExactlyOnceWith("server", true);
});

it("opens project setup before creating a session when dev commands are missing", async () => {
  vi.mocked(ConfigService.GetProject).mockResolvedValue({ path: root, devCommands: [] } as never);
  render(ProjectDevPreview, { project });
  await fireEvent.click(await screen.findByRole("button", { name: "Configure dev commands" }));
  expect([nav.overlay, nav.overlayProject, nav.overlayTab]).toEqual(["project", project, "worktree"]);
  expect(store.openManual).not.toHaveBeenCalled();
});

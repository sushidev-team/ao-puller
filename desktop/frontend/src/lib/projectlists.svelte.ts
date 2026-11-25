function readNames(key: string): string[] {
  try {
    const names: unknown = JSON.parse(localStorage.getItem(key) ?? "[]");
    if (!Array.isArray(names)) return [];
    const valid = names.filter((name): name is string => typeof name === "string" && name !== "");
    return [...new Set(valid)];
  } catch { return []; }
}

class ProjectList {
  names = $state<string[]>([]);
  constructor(private key: string, limit?: number) {
    this.names = readNames(key).slice(0, limit);
  }

  protected save(names: string[]) {
    this.names = names;
    try { localStorage.setItem(this.key, JSON.stringify(names)); } catch { /* Keep the choice for this visit. */ }
  }

  rename(from: string, to: string) {
    if (!this.names.includes(from)) return;
    const renamed = this.names.map(name => name === from ? to : name);
    this.save([...new Set(renamed)]);
  }

  remove(removed: string[]) {
    const kept = this.names.filter(name => !removed.includes(name));
    if (kept.length !== this.names.length) this.save(kept);
  }
}

class Favorites extends ProjectList {
  toggle(name: string) {
    if (this.names.includes(name)) this.remove([name]);
    else this.save([...this.names, name]);
  }
}

const recentLimit = 5;
class RecentProjects extends ProjectList {
  visit(name: string) {
    if (!name || this.names[0] === name) return;
    this.save([name, ...this.names.filter(id => id !== name)].slice(0, recentLimit));
  }
}

export const projectFavorites = new Favorites("lola.sidebar.favorite-projects");
export const recentProjects = new RecentProjects("lola.recent-projects", recentLimit);

export function renameListedProject(from: string, to: string) {
  projectFavorites.rename(from, to);
  recentProjects.rename(from, to);
}

export function removeListedProjects(names: string[]) {
  projectFavorites.remove(names);
  recentProjects.remove(names);
}

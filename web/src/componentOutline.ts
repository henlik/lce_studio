import type { ComponentDefinitionDraft, ComponentDesignDocument, DesignSelection } from './componentDesignTypes';

export interface ComponentOutlineRow {
  key: string;
  name: string;
  definitionId: string;
  path: string[];
  depth: number;
  placeholder: boolean;
  childId?: string;
}
export interface ComponentOutline {
  rootId: string;
  path: string[];
  rows: ComponentOutlineRow[];
  truncated: boolean;
}
const maxDepth = 16, maxRows = 200;

/** Keep a valid occurrence's design context while direct library opens stand alone. */
export function componentOutline(document: ComponentDesignDocument, selection: DesignSelection): ComponentOutline {
  const definitions = new Map<string, ComponentDefinitionDraft>();
  for (const definition of document.definitions) if (!definitions.has(definition.id)) definitions.set(definition.id, definition);
  const selected = definitions.get(selection.definitionId);
  if (!selected) return { rootId: '', path: [], rows: [], truncated: false };

  let path = [selected.id];
  const candidate = selection.path;
  if (Array.isArray(candidate) && candidate.length && candidate.length <= maxDepth + 1 && candidate.every(part => typeof part === 'string')) {
    let reached = definitions.get(candidate[0]!);
    const ancestors = new Set<string>();
    for (let index = 1; reached && index < candidate.length; index++) {
      // The renderer includes a cycle-closing occurrence, then stops. A saved
      // selection cannot continue through that row into an invisible descendant.
      if (ancestors.has(reached.id)) { reached = undefined; break; }
      ancestors.add(reached.id);
      const child = reached.children.find(item => item.id === candidate[index]);
      reached = child?.definitionId ? definitions.get(child.definitionId) : undefined;
    }
    if (reached?.id === selected.id) path = [...candidate];
  }

  const result: ComponentOutline = { rootId: path[0]!, path, rows: [], truncated: false };
  function visit(definition: ComponentDefinitionDraft, occurrence: string[], depth: number, ancestors: Set<string>, name = definition.name) {
    if (result.rows.length >= maxRows) { result.truncated = true; return; }
    result.rows.push({ key: JSON.stringify(occurrence), name, definitionId: definition.id, path: [...occurrence], depth, placeholder: false });
    // Include the repeated occurrence itself, then stop this cyclic branch.
    if (ancestors.has(definition.id)) return;
    if (depth === maxDepth) { if (definition.children.length) result.truncated = true; return; }
    const branch = new Set(ancestors).add(definition.id);
    for (const child of definition.children) {
      if (result.rows.length >= maxRows) { result.truncated = true; break; }
      const childPath = [...occurrence, child.id];
      const implementation = child.definitionId ? definitions.get(child.definitionId) : undefined;
      if (implementation) visit(implementation, childPath, depth + 1, branch, child.name);
      else result.rows.push({
        key: JSON.stringify(childPath), name: child.name + (child.definitionId ? ' (missing definition)' : ''),
        definitionId: definition.id, path: [...occurrence], depth: depth + 1, placeholder: true, childId: child.id,
      });
    }
  }
  visit(definitions.get(result.rootId)!, [result.rootId], 0, new Set());
  return result;
}

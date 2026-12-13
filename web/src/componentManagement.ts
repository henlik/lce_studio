import type { ComponentDesignDocument } from './componentDesignTypes';

export interface ComponentLock {
  locked: boolean;
  direct: boolean;
  owners: { id: string; name: string }[];
  reason: string;
}

export interface ComponentReference {
  definitionId: string;
  name: string;
  childId: string;
  childName: string;
}

/** Locks protect shared definitions, including descendants unless explicitly scoped. */
export function componentLock(document: ComponentDesignDocument, id: string): ComponentLock {
  const definitions = new Map(document.definitions.map(definition => [definition.id, definition]));
  const target = definitions.get(id);
  if (!target) return { locked: false, direct: false, owners: [], reason: '' };

  const owners: ComponentLock['owners'] = [];
  for (const owner of document.definitions) {
    if (owner.editor?.locked !== true) continue;
    let protects = owner.id === id;
    if (!protects && owner.editor.lockScope !== 'component') {
      const pending = [owner.id], visited = new Set<string>();
      while (pending.length && !protects) {
        const current = pending.pop()!;
        if (visited.has(current)) continue;
        visited.add(current);
        const definition = definitions.get(current);
        if (!definition) continue;
        for (const child of definition.children) {
          if (!child.definitionId || !definitions.has(child.definitionId)) continue;
          if (child.definitionId === id) { protects = true; break; }
          if (!visited.has(child.definitionId)) pending.push(child.definitionId);
        }
      }
    }
    if (protects) owners.push({ id: owner.id, name: owner.name });
  }

  const direct = target.editor?.locked === true;
  const reason = owners.length
    ? 'Locked by ' + owners.map(owner => owner.name).join(', ') + '. Unlock the protecting component before editing or deleting.'
    : '';
  return { locked: owners.length > 0, direct, owners, reason };
}

/** Self references disappear with their definition; references from others do not. */
export function componentReferences(document: ComponentDesignDocument, id: string): ComponentReference[] {
  return document.definitions.flatMap(owner => owner.id === id ? [] : owner.children
    .filter(child => child.definitionId === id)
    .map(child => ({ definitionId: owner.id, name: owner.name, childId: child.id, childName: child.name })));
}

export function componentDeleteReason(document: ComponentDesignDocument, id: string): string {
  if (!document.definitions.some(definition => definition.id === id)) return 'This component no longer exists.';
  const lock = componentLock(document, id);
  if (lock.locked) return lock.reason;
  const references = componentReferences(document, id);
  if (!references.length) return '';
  const parents = [...new Set(references.map(reference => reference.name))];
  return 'Used by ' + parents.join(', ') + '. Remove its owned references before deleting this component.';
}

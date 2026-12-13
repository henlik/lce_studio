// A conservative UI guard for the existing independent workbenches. The server
// still enforces permissions; controls that author or execute need an engineer.
export function viewerButtonAllowed(label: string, navigation = false, readOnlyAction = false): boolean {
  if (readOnlyAction) return true;
  if (/\b(new|add|create|import|install|publish|delete|remove|save|run|simulate|validate|compile|prepare|extract|format|rename|apply|reset|restart|dispatch|deliver|retry|record|start live|continue|send|submit|attach|embed|migrate|organize|generate|auto-arrange|move earlier|move later|check connections)\b/i.test(label)) return false;
  return navigation || /\b(export|download|history|previous|next|back|forward|fit|zoom|collapse|expand|hide|show|close|dismiss|inspect|select|locate|refresh|open saved|load saved|saved executions|latest position|go to start|readable size)\b/i.test(label);
}

export function viewerInputAllowed(type: string, label: string, readOnlyAction = false): boolean {
  return readOnlyAction || type === "range" || type === "search" || /\b(search|filter|workflow stage|recorded visit|load saved|open saved|trace step|replay speed)\b/i.test(label);
}

type LogEntry = { time: string[] | null; message: string[] | null };
export function Logs({app, project}: {app: string; project: string}) {
  const [query, setQuery] = React.useState("");
  const [entries, setEntries] = React.useState<LogEntry[]>([]);
  const [status, setStatus] = React.useState("");
  const current = React.useRef<AbortController | null>(null);
  React.useEffect(() => () => current.current?.abort(), []);
  async function search(event: React.FormEvent) {
    event.preventDefault();
    current.current?.abort();
    const controller = new AbortController();
    current.current = controller;
    setEntries([]);
    setStatus("Searching…");
    try {
      const url = new URL("extensions/argoorbit/v1/logs", document.baseURI);
      url.searchParams.set("q", query);
      const response = await fetch(url, {signal: controller.signal, cache:"no-store", headers:{"Argocd-Application-Name":app,"Argocd-Project-Name":project}});
      if (!response.ok) throw Error("Log search unavailable (HTTP " + response.status + ")");
      const data: LogEntry[] = await response.json();
      if (!Array.isArray(data)) throw Error("Unexpected log response");
      if (!controller.signal.aborted) {setEntries(data); setStatus(data.length + " entries");}
    } catch (e) { if (!controller.signal.aborted) setStatus(e instanceof Error ? e.message : "Log search failed"); }
  }
  return <section><h2>Historical logs</h2><form className="ao-tools" onSubmit={search}><label>Message contains<input value={query} maxLength={256} onChange={event=>setQuery(event.target.value)} /></label><button>Search past hour</button></form><p role="status">{status}</p>{entries.map((entry,i)=><details key={i}><summary>{entry.time?.[0]} · {entry.message?.[0]?.slice(0,120)}</summary><pre style={{whiteSpace:"pre-wrap",overflowWrap:"anywhere"}}>{entry.message?.join("\n")}</pre></details>)}</section>;
}

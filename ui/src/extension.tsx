import { Logs } from "./Logs";
import css from "./style.css";

type Resource = {
  name: string;
  kind: string;
  namespace?: string;
  uid?: string;
  health?: { status?: string };
};
type Application = {
  metadata: { name: string; namespace: string; uid?: string };
  spec: {
    project: string;
    destination: { name?: string; server?: string; namespace?: string };
  };
  status?: {
    health?: { status?: string };
    sync?: { status?: string };
    resources?: Resource[];
  };
};
type Props = {
  application: Application;
  resource: {
    kind: string;
    metadata: {
      name: string;
      namespace?: string;
      ownerReferences?: Resource[];
    };
  };
  tree?: { nodes?: Resource[] };
};
declare const extensionsAPI: {
  registerSystemLevelExtension(
    component: typeof Inventory,
    title: string,
    path: string,
    icon: string,
  ): void;
  registerResourceExtension(
    component: typeof Inspector,
    group: string,
    kind: string,
    title: string,
  ): void;
};
function Shell({
  title,
  children,
}: React.PropsWithChildren<{ title: string }>) {
  return (
    <section className="ao-shell">
      <style>{css}</style>
      <header>
        <svg width="30" height="30" viewBox="0 0 32 32" aria-hidden="true">
          <circle cx="16" cy="16" r="8" fill="currentColor" />
          <ellipse
            cx="16"
            cy="16"
            rx="15"
            ry="5"
            transform="rotate(-35 16 16)"
            stroke="currentColor"
            fill="none"
          />
        </svg>
        ArgoOrbit
      </header>
      <h1>{title}</h1>
      {children}
    </section>
  );
}
function Table({
  head,
  rows,
}: {
  head: string[];
  rows: { id: string; cells: React.ReactNode[] }[];
}) {
  return (
    <div className="ao-scroll">
      <table>
        <thead>
          <tr>
            {head.map((h) => (
              <th key={h} scope="col">
                {h}
              </th>
            ))}
          </tr>
        </thead>
        <tbody>
          {rows.map((row) => (
            <tr key={row.id}>
              {row.cells.map((c, i) => (
                <td key={head[i]}>{c}</td>
              ))}
            </tr>
          ))}
        </tbody>
      </table>
      {!rows.length && <p>No matching resources.</p>}
    </div>
  );
}
function Inventory() {
  const [apps, setApps] = React.useState<Application[]>([]);
  const [state, setState] = React.useState("Loading applications…");
  const [generation, refresh] = React.useReducer((n) => n + 1, 0);
  const [search, find] = React.useState("");
  const [project, select] = React.useState("");
  React.useEffect(() => {
    const controller = new AbortController();
    setApps([]);
    setState("Loading applications…");
    async function load() {
      try {
        const url = new URL("api/v1/applications", document.baseURI);
        url.searchParams.set(
          "fields",
          "items.metadata.name,items.metadata.namespace,items.spec.project,items.spec.destination,items.status.health.status,items.status.sync.status",
        );
        const response = await fetch(url, {
          signal: controller.signal,
          credentials: "same-origin",
          cache: "no-store",
        });
        if (!response.ok)
          throw Error("Argo CD returned HTTP " + response.status);
        const data = await response.json();
        if (data.items != null && !Array.isArray(data.items))
          throw Error("Unexpected application list");
        if (!controller.signal.aborted) {
          setApps(data.items ?? []);
          setState("");
        }
      } catch (error) {
        if (!controller.signal.aborted)
          setState(
            error instanceof Error
              ? error.message
              : "Application inventory unavailable",
          );
      }
    }
    void load();
    return () => controller.abort();
  }, [generation]);
  const visible = apps.filter(
    (a) =>
      (!project || a.spec.project === project) &&
      a.metadata.name.toLowerCase().includes(search.toLowerCase()),
  );
  return (
    <Shell title="Application inventory">
      <div className="ao-tools">
        <label>
          Find application
          <input
            type="search"
            value={search}
            onChange={(e) => find(e.target.value)}
          />
        </label>
        <label>
          Project
          <select value={project} onChange={(e) => select(e.target.value)}>
            <option value="">All projects</option>
            {[...new Set(apps.map((a) => a.spec.project))].sort().map((p) => (
              <option key={p}>{p}</option>
            ))}
          </select>
        </label>
        <button onClick={refresh}>Refresh</button>
      </div>
      {state ? (
        <p role="status">{state}</p>
      ) : (
        <>
          <div className="ao-stats">
            {[
              ["Applications", visible.length],
              [
                "Healthy",
                visible.filter((a) => a.status?.health?.status === "Healthy")
                  .length,
              ],
              [
                "Out of sync",
                visible.filter((a) => a.status?.sync?.status === "OutOfSync")
                  .length,
              ],
            ].map(([label, n]) => (
              <div key={label}>
                <strong>{n}</strong>
                {label}
              </div>
            ))}
          </div>
          <Table
            head={["Application", "Project", "Cluster", "Health", "Sync"]}
            rows={visible.map((a) => {
              const path = [a.metadata.namespace, a.metadata.name]
                .map(encodeURIComponent)
                .join("/");
              return {
                id: path,
                cells: [
                  <a
                    href={
                      new URL("applications/" + path, document.baseURI).href
                    }
                  >
                    {a.metadata.name}
                  </a>,
                  a.spec.project,
                  a.spec.destination.name ?? a.spec.destination.server,
                  a.status?.health?.status ?? "Unknown",
                  a.status?.sync?.status ?? "Unknown",
                ],
              };
            })}
          />
        </>
      )}
    </Shell>
  );
}
function ApplicationLogs({ application }: { application: Application }) {
  const { name, namespace, uid } = application.metadata;
  const { project, destination } = application.spec;
  if (
    !uid || !name || !namespace || !project || !destination.name ||
    destination.server || !destination.namespace
  ) {
    return (
      <section>
        <h2>Historical logs</h2>
        <p role="status">
          Historical logs require a current Application identity, named cluster,
          and destination namespace.
        </p>
      </section>
    );
  }
  // The host can reuse this component for a new Application or destination.
  // Recreate the log view, including its request cancellation and local state.
  const key = JSON.stringify([
    namespace, name, uid, project, destination.name, destination.namespace,
  ]);
  return <Logs key={key} app={namespace + ":" + name} project={project} />;
}

function Inspector({ resource, tree, application }: Props) {
  const rows =
    resource.kind === "Application"
      ? (tree?.nodes ?? [])
      : (resource.metadata.ownerReferences ?? []);
  return (
    <Shell title={resource.metadata.name}>
      {resource.kind === "Application" && <ApplicationLogs application={application} />}
      <p>
        {resource.kind} · {resource.metadata.namespace ?? "Cluster scope"}
      </p>
      <h2>
        {resource.kind === "Application"
          ? "Managed resources"
          : "Owner references"}
      </h2>
      <Table
        head={["Kind", "Name", "Namespace"]}
        rows={rows.map((r) => ({
          id: r.uid ?? [r.kind, r.namespace, r.name].join("/"),
          cells: [r.kind, r.name, r.namespace ?? "—"],
        }))}
      />
    </Shell>
  );
}
extensionsAPI.registerSystemLevelExtension(
  Inventory,
  "ArgoOrbit",
  "/argoorbit",
  "fa-satellite",
);
extensionsAPI.registerResourceExtension(Inspector, "**", "**", "ArgoOrbit");

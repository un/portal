import { MonitoringConsole } from "@/app/monitoring/monitoring-console";

type MonitoringPageProps = {
  searchParams?: Promise<Record<string, string | string[] | undefined>> | Record<string, string | string[] | undefined>;
};

const DEFAULT_NETWORK = "net_default";

export default async function MonitoringPage(props: MonitoringPageProps) {
  const searchParams = await resolveSearchParams(props.searchParams);
  const networkId = firstParam(searchParams.network_id) ?? DEFAULT_NETWORK;

  return (
    <main className="page-shell">
      <section className="hero">
        <span className="pill">Monitoring</span>
        <h1>Active Ports and Audit Events</h1>
        <p className="muted">Live active-port telemetry plus scoped audit feed with revoke controls.</p>
      </section>
      <MonitoringConsole networkId={networkId} />
    </main>
  );
}

async function resolveSearchParams(
  value: MonitoringPageProps["searchParams"],
): Promise<Record<string, string | string[] | undefined>> {
  if (!value) {
    return {};
  }
  return value instanceof Promise ? await value : value;
}

function firstParam(value: string | string[] | undefined): string | undefined {
  if (typeof value === "string") {
    return value;
  }
  if (Array.isArray(value)) {
    return value[0];
  }
  return undefined;
}

import { PoliciesConsole } from "@/app/policies/policies-console";

type PoliciesPageProps = {
  searchParams?: Promise<Record<string, string | string[] | undefined>> | Record<string, string | string[] | undefined>;
};

const DEFAULT_NETWORK = "net_default";

export default async function PoliciesPage(props: PoliciesPageProps) {
  const searchParams = await resolveSearchParams(props.searchParams);
  const networkId = firstParam(searchParams.network_id) ?? DEFAULT_NETWORK;

  return (
    <main className="page-shell">
      <section className="hero">
        <span className="pill">Policy controls</span>
        <h1>Policy Editing</h1>
        <p className="muted">Backend policy updates are keyed by network, node, and remote port mapping tuple.</p>
      </section>
      <PoliciesConsole networkId={networkId} />
    </main>
  );
}

async function resolveSearchParams(
  value: PoliciesPageProps["searchParams"],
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

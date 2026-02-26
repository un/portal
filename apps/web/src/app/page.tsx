import { scopeSummary } from "@/lib/scope";

export default function HomePage() {
  return (
    <main>
      <h1>Tidy Planet Control Panel</h1>
      <p>{scopeSummary()}</p>
    </main>
  );
}

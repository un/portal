import { OnboardingConsole } from "@/app/onboarding/onboarding-console";

export default function OnboardingPage() {
  return (
    <main className="page-shell">
      <section className="hero">
        <span className="pill">Step 2-3</span>
        <h1>Network and Node Onboarding</h1>
        <p className="muted">Create a tenant network, then issue a one-time bootstrap token for node enrollment.</p>
      </section>
      <OnboardingConsole />
    </main>
  );
}

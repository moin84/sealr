import { useState } from "react";
import { type Account, AccountStep } from "./setup/AccountStep";
import { CodeStep } from "./setup/CodeStep";
import { OrganizationStep } from "./setup/OrganizationStep";

type Step = "code" | "account" | "org";

/** One-time super admin signup: code → email & password → organization. */
export function SetupPage() {
  const [step, setStep] = useState<Step>("code");
  const [code, setCode] = useState("");
  const [account, setAccount] = useState<Account | null>(null);

  if (step === "code")
    return (
      <CodeStep
        onDone={(c) => {
          setCode(c);
          setStep("account");
        }}
      />
    );
  if (step === "account" || !account)
    return (
      <AccountStep
        onDone={(a) => {
          setAccount(a);
          setStep("org");
        }}
      />
    );
  return <OrganizationStep code={code} account={account} onBack={() => setStep("account")} />;
}

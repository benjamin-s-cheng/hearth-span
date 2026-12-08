"use client";

import { useState } from "react";
import { hearthUrl, readAsk, type AskResult } from "../lib/ask.ts";

export default function Page() {
  const [question, setQuestion] = useState("what cone does the kiln top out at");
  const [result, setResult] = useState<AskResult | null>(null);
  const [error, setError] = useState("");

  async function onSubmit(event: React.FormEvent) {
    event.preventDefault();
    setError("");
    try {
      const response = await fetch(`${hearthUrl()}/ask`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ question }),
      });
      setResult(readAsk(await response.json()));
    } catch {
      setError("The Go desk is not running.");
    }
  }

  return (
    <main>
      <h1>hearth span</h1>
      <form onSubmit={onSubmit}>
        <textarea value={question} onChange={(event) => setQuestion(event.target.value)} rows={4} style={{ width: "100%" }} />
        <button type="submit">Ask</button>
      </form>
      {error ? <p>{error}</p> : null}
      {result ? (
        <article>
          <p>{result.reply}</p>
          {result.source ? <p>source: {result.source}</p> : null}
        </article>
      ) : null}
    </main>
  );
}

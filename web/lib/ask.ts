export type AskResult = {
  reply: string;
  source?: string;
  refused: boolean;
};

export function readAsk(payload: unknown): AskResult {
  if (!payload || typeof payload !== "object") {
    return { reply: "The desk did not answer.", refused: true };
  }
  const body = payload as { reply?: unknown; source?: unknown; refused?: unknown };
  if (typeof body.reply !== "string" || body.reply.trim() === "") {
    return { reply: "The desk did not answer.", refused: true };
  }
  return {
    reply: body.reply,
    source: typeof body.source === "string" ? body.source : undefined,
    refused: Boolean(body.refused),
  };
}

export function hearthUrl(): string {
  return process.env.NEXT_PUBLIC_HEARTH_URL || "http://localhost:8710";
}

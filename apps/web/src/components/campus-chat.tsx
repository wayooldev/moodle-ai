import { ChevronDown, ChevronUp, Sparkles } from "lucide-react";
import { useState } from "react";
import { Alert } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { chatFetch, friendlyChatError } from "@/lib/chat-errors";
import { cn } from "@/lib/utils";

type ChatMessage = {
  id: string;
  role: "user" | "assistant";
  text: string;
  tool?: boolean;
};

function ThinkingIndicator() {
  return (
    <div
      className="mr-8 flex items-center gap-2 rounded-lg bg-[var(--surface-2)] px-3 py-2 text-sm text-[var(--muted)]"
      aria-live="polite"
      aria-label="El asistente está pensando"
    >
      <Sparkles className="h-3.5 w-3.5 animate-pulse text-[var(--accent)]" />
      <span>Pensando</span>
      <span className="inline-flex gap-0.5">
        <span className="animate-bounce [animation-delay:0ms]">.</span>
        <span className="animate-bounce [animation-delay:150ms]">.</span>
        <span className="animate-bounce [animation-delay:300ms]">.</span>
      </span>
    </div>
  );
}

function ChatError({ message, detail }: { message: string; detail?: string }) {
  const [open, setOpen] = useState(false);
  return (
    <Alert tone="error" title="No se pudo responder">
      <p>{message}</p>
      {detail ? (
        <div className="mt-2">
          <button
            type="button"
            className="inline-flex items-center gap-1 text-xs font-medium underline-offset-2 hover:underline"
            onClick={() => setOpen((v) => !v)}
            aria-expanded={open}
          >
            {open ? (
              <ChevronUp className="h-3.5 w-3.5" />
            ) : (
              <ChevronDown className="h-3.5 w-3.5" />
            )}
            {open ? "Ocultar detalle" : "Ver detalle técnico"}
          </button>
          {open ? (
            <pre className="mt-2 max-h-40 overflow-auto rounded-md border border-[var(--danger-border)] bg-black/25 p-2 text-[11px] leading-relaxed whitespace-pre-wrap text-[var(--fg)]/90">
              {detail}
            </pre>
          ) : null}
        </div>
      ) : null}
    </Alert>
  );
}

export function CampusChat({ className }: { className?: string }) {
  const [input, setInput] = useState("");
  const [messages, setMessages] = useState<ChatMessage[]>([]);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<{
    message: string;
    detail?: string;
  } | null>(null);

  async function send(text: string) {
    const nextMessages = [
      ...messages,
      { id: crypto.randomUUID(), role: "user" as const, text },
    ];
    setMessages(nextMessages);
    setBusy(true);
    setError(null);
    const assistantId = crypto.randomUUID();
    try {
      const res = await chatFetch("/api/chat", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
          messages: nextMessages.map((m) => ({
            role: m.role,
            content: m.text,
          })),
        }),
      });
      const reader = res.body?.getReader();
      if (!reader) throw new Error("Sin stream");
      const decoder = new TextDecoder();
      let buffer = "";
      let assistant = "";
      setMessages((prev) => [
        ...prev,
        { id: assistantId, role: "assistant", text: "" },
      ]);
      while (true) {
        const { done, value } = await reader.read();
        if (done) break;
        buffer += decoder.decode(value, { stream: true });
        const chunks = buffer.split("\n\n");
        buffer = chunks.pop() || "";
        for (const chunk of chunks) {
          const line = chunk.split("\n").find((l) => l.startsWith("data:"));
          if (!line) continue;
          const payload = line.slice(5).trim();
          if (payload === "[DONE]") continue;
          const event = JSON.parse(payload) as {
            type?: string;
            text?: string;
            name?: string;
          };
          if (event.type === "tool") {
            setMessages((prev) =>
              prev.map((m) =>
                m.id === assistantId ? { ...m, tool: true } : m,
              ),
            );
          }
          if (event.type === "text" && event.text) {
            assistant += event.text;
            setMessages((prev) =>
              prev.map((m) =>
                m.id === assistantId
                  ? { ...m, text: assistant, tool: false }
                  : m,
              ),
            );
          }
          if (event.type === "error") {
            throw Object.assign(new Error(event.text || "Chat failed"), {
              detail: event.text,
            });
          }
        }
      }
    } catch (err) {
      const detail =
        err && typeof err === "object" && "detail" in err
          ? String((err as { detail?: unknown }).detail || "")
          : err instanceof Error
            ? err.message
            : "Error";
      const mapped = friendlyChatError(undefined, detail);
      setError({
        message: err instanceof Error ? err.message : mapped.message,
        detail: mapped.detail,
      });
    } finally {
      setBusy(false);
    }
  }

  const showThinking =
    busy && !messages.some((m) => m.role === "assistant" && m.text.trim());

  return (
    <div
      className={cn(
        "flex h-full min-h-[420px] flex-col rounded-xl border border-[var(--border)] bg-[var(--surface)]/70",
        className,
      )}
    >
      <div className="flex-1 space-y-3 overflow-y-auto px-4 py-4">
        {messages.length === 0 && !busy ? (
          <div className="flex flex-col items-start gap-3 py-6">
            <div className="flex h-10 w-10 items-center justify-center rounded-full bg-[var(--accent)]/15 text-[var(--accent)]">
              <Sparkles className="h-5 w-5" aria-hidden />
            </div>
            <p className="max-w-md text-sm text-[var(--muted)]">
              Prueba con: «¿Qué cursos tengo?», «¿Qué entregas me faltan?» o
              «¿Hay algo en el calendario esta semana?»
            </p>
          </div>
        ) : null}

        {messages.map((message) => (
          <div
            key={message.id}
            className={
              message.role === "user"
                ? "ml-8 rounded-lg bg-[var(--accent)]/15 px-3 py-2 text-sm"
                : "mr-8 rounded-lg bg-[var(--surface-2)] px-3 py-2 text-sm"
            }
          >
            <p className="mb-1 text-[10px] uppercase tracking-wide text-[var(--muted)]">
              {message.role === "user" ? "Tú" : "Asistente"}
            </p>
            {message.tool ? (
              <p className="mt-1 text-xs text-[var(--muted)]">
                Consultando campus…
              </p>
            ) : (
              <p className="whitespace-pre-wrap">{message.text}</p>
            )}
          </div>
        ))}

        {showThinking ? <ThinkingIndicator /> : null}
        {error ? (
          <ChatError
            message={error.message}
            detail={error.detail || error.message}
          />
        ) : null}
      </div>

      <form
        className="flex gap-2 border-t border-[var(--border)] p-3"
        onSubmit={(e) => {
          e.preventDefault();
          const text = input.trim();
          if (!text || busy) return;
          setInput("");
          void send(text);
        }}
      >
        <Input
          value={input}
          onChange={(e) => setInput(e.target.value)}
          placeholder="¿Qué cursos tengo esta semana?"
          aria-label="Mensaje al asistente"
          disabled={busy}
        />
        <Button type="submit" disabled={busy || !input.trim()}>
          {busy ? "…" : "Enviar"}
        </Button>
      </form>
    </div>
  );
}

import { FormEvent, useEffect, useRef, useState } from "react";
import { Download, Eraser, Send, Terminal } from "lucide-react";
import { apiGet, apiPost } from "../../lib/api";
import type { Server } from "../../lib/types";
import { useToast } from "../Toast";

type Line = { text: string; time?: number };
type WireMessage = { type: string; status?: string; pid?: number; line?: string; message?: string };

export function ConsoleTab({
  server,
  onStatus,
}: {
  server: Server;
  onStatus: (status: string, pid: number) => void;
}) {
  const toast = useToast();
  const [lines, setLines] = useState<Line[]>([]);
  const [input, setInput] = useState("");
  const [connected, setConnected] = useState(false);
  const [sending, setSending] = useState(false);
  const wsRef = useRef<WebSocket | null>(null);
  const outRef = useRef<HTMLDivElement | null>(null);

  useEffect(() => {
    let alive = true;
    let reconnectTimer = 0;

    async function boot() {
      try {
        const data = await apiGet<{ lines: string[] }>(`/api/servers/${server.id}/console`);
        if (!alive) return;
        setLines((data.lines || []).map((text) => ({ text })));
      } catch {
        // no log yet
      }
      connect();
    }

    function connect() {
      if (!alive) return;
      const scheme = window.location.protocol === "https:" ? "wss" : "ws";
      const ws = new WebSocket(`${scheme}://${window.location.host}/api/servers/${server.id}/console/ws`);
      wsRef.current = ws;
      ws.onopen = () => {
        if (alive) setConnected(true);
      };
      ws.onclose = () => {
        if (!alive) return;
        setConnected(false);
        reconnectTimer = window.setTimeout(connect, 2500);
      };
      ws.onerror = () => {
        setConnected(false);
      };
      ws.onmessage = (event) => {
        let msg: WireMessage;
        try {
          msg = JSON.parse(event.data) as WireMessage;
        } catch {
          return;
        }
        if (msg.type === "log" && msg.line !== undefined) {
          setLines((prev) => [...prev.slice(-999), { text: msg.line || "", time: Date.now() }]);
        } else if (msg.type === "status" && msg.status) {
          onStatus(msg.status, msg.pid ?? 0);
        } else if (msg.type === "error" && msg.message) {
          setLines((prev) => [...prev.slice(-999), { text: `!! ${msg.message}`, time: Date.now() }]);
        }
      };
    }

    boot();
    return () => {
      alive = false;
      window.clearTimeout(reconnectTimer);
      wsRef.current?.close();
      wsRef.current = null;
    };
  }, [server.id]);

  useEffect(() => {
    const el = outRef.current;
    if (el) el.scrollTop = el.scrollHeight;
  }, [lines]);

  async function send(e: FormEvent) {
    e.preventDefault();
    const line = input.trim();
    if (!line) return;
    setSending(true);
    try {
      if (wsRef.current?.readyState === WebSocket.OPEN) {
        wsRef.current.send(JSON.stringify({ type: "command", line }));
      } else {
        await apiPost(`/api/servers/${server.id}/command`, { line });
      }
      setInput("");
    } catch (err) {
      toast.push(err instanceof Error ? err.message : "command failed", "error");
    } finally {
      setSending(false);
    }
  }

  function download() {
    const blob = new Blob([lines.map((line) => line.text).join("\n")], { type: "text/plain" });
    const url = URL.createObjectURL(blob);
    const a = document.createElement("a");
    a.href = url;
    a.download = `${server.name.replace(/[^a-zA-Z0-9._-]+/g, "-")}-console.txt`;
    a.click();
    URL.revokeObjectURL(url);
  }

  return (
    <div className="console-card">
      <div className="console-head">
        <div className="console-title">
          <span className="console-lights">
            <i />
            <i />
            <i />
          </span>
          <Terminal size={15} />
          <span>{server.name.toLowerCase().replaceAll(" ", "-")} / console</span>
        </div>
        <div className="console-tools">
          <span className={`console-connection ${connected ? "on" : ""}`}>
            <span className="status-dot" /> {connected ? "live" : "reconnecting"}
          </span>
          <button className="console-tool" onClick={download} title="download log">
            <Download size={14} />
          </button>
          <button className="console-tool" onClick={() => setLines([])} title="clear view">
            <Eraser size={14} />
          </button>
        </div>
      </div>
      <div className="console-output" ref={outRef}>
        {lines.length === 0 && (
          <div className="console-empty">
            <Terminal size={22} />
            <p>no output yet. start the server and this window comes alive.</p>
          </div>
        )}
        {lines.map((line, i) => (
          <div className={`console-line ${lineClass(line.text)}`} key={`${i}-${line.text.slice(0, 24)}`}>
            {line.text}
          </div>
        ))}
      </div>
      <form className="console-input" onSubmit={send}>
        <span className="console-prompt">›</span>
        <input
          value={input}
          onChange={(e) => setInput(e.target.value)}
          placeholder={server.status === "running" ? "type a command and press enter..." : "server is not running"}
          disabled={sending || server.status !== "running"}
          spellCheck={false}
        />
        <button className="console-send" disabled={!input.trim() || sending || server.status !== "running"} type="submit">
          <Send size={14} />
        </button>
      </form>
    </div>
  );
}

function lineClass(line: string): string {
  const lower = line.toLowerCase();
  if (lower.includes("/error") || lower.includes("exception") || lower.includes("error]")) return "line-error";
  if (lower.includes("/warn") || lower.includes("warning")) return "line-warn";
  if (lower.includes("joined the game") || lower.includes("done (")) return "line-good";
  if (lower.includes("left the game") || lower.includes("stopping")) return "line-muted";
  return "";
}

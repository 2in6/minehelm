const labels: Record<string, string> = {
  running: "running",
  starting: "starting",
  stopping: "stopping",
  stopped: "stopped",
  creating: "installing",
  error: "error",
};

export function StatusPill({ status, large = false }: { status: string; large?: boolean }) {
  const label = labels[status] ?? status;
  return (
    <span className={`status-pill status-${status} ${large ? "status-large" : ""}`}>
      <span className="status-dot" />
      {label}
    </span>
  );
}

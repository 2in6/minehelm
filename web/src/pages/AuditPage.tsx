import { useEffect, useMemo, useState } from "react";
import { Search, ScrollText } from "lucide-react";
import { apiGet } from "../lib/api";
import type { Audit } from "../lib/types";
import { PageHeader } from "../components/PageHeader";
import { Avatar } from "../components/Avatar";
import { formatDate, timeAgo } from "../lib/format";
import { EmptyState } from "../components/EmptyState";

export function AuditPage() {
  const [items, setItems] = useState<Audit[]>([]);
  const [query, setQuery] = useState("");
  const [loaded, setLoaded] = useState(false);

  useEffect(() => {
    apiGet<Audit[]>("/api/audit")
      .then(setItems)
      .finally(() => setLoaded(true));
  }, []);

  const filtered = useMemo(() => {
    const q = query.trim().toLowerCase();
    if (!q) return items;
    return items.filter((item) =>
      `${item.username} ${item.action} ${item.target} ${item.detail}`.toLowerCase().includes(q),
    );
  }, [items, query]);

  return (
    <div>
      <PageHeader
        eyebrow="history"
        title="audit log"
        subtitle="a quiet record of who did what. no ip addresses, just actions."
      />
      <div className="toolbar">
        <div className="search-field">
          <Search size={16} />
          <input value={query} onChange={(e) => setQuery(e.target.value)} placeholder="filter activity..." />
        </div>
      </div>

      {!loaded ? (
        <div className="panel skeleton-panel">reading history...</div>
      ) : filtered.length === 0 ? (
        <div className="panel">
          <EmptyState icon={ScrollText} title="nothing here" body="actions will show up as people use the panel." />
        </div>
      ) : (
        <div className="panel audit-panel">
          <div className="audit-row audit-head">
            <span>who</span>
            <span>what</span>
            <span>target</span>
            <span>when</span>
          </div>
          {filtered.map((item) => (
            <div className="audit-row" key={item.id}>
              <span className="audit-user">
                <Avatar user={{ username: item.username || "system" }} size={28} />
                <span>
                  <strong>{item.username || "system"}</strong>
                  <small>{item.detail}</small>
                </span>
              </span>
              <span className="audit-action">{item.action.replaceAll(".", " ")}</span>
              <span className="audit-target">{item.target}</span>
              <span className="audit-time" title={formatDate(item.created_at)}>
                {timeAgo(item.created_at)}
              </span>
            </div>
          ))}
        </div>
      )}
    </div>
  );
}

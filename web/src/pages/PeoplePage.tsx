import { useEffect, useState } from "react";
import { CalendarDays, UserRound, Users } from "lucide-react";
import { apiGet } from "../lib/api";
import type { User } from "../lib/types";
import { useApp } from "../lib/context";
import { formatDate } from "../lib/format";
import { PageHeader } from "../components/PageHeader";
import { Avatar } from "../components/Avatar";

export function PeoplePage() {
  const { user: me } = useApp();
  const [users, setUsers] = useState<User[]>([]);
  const [loaded, setLoaded] = useState(false);

  useEffect(() => {
    apiGet<User[]>("/api/users")
      .then(setUsers)
      .finally(() => setLoaded(true));
  }, []);

  return (
    <div>
      <PageHeader
        eyebrow="crew"
        title="people"
        subtitle="every account on this panel. everyone here is trusted."
      />

      {!loaded ? (
        <div className="panel skeleton-panel">loading people...</div>
      ) : (
        <div className="people-grid">
          {users.map((user, i) => (
            <article className="person-card" key={user.id}>
              <div
                className="person-banner"
                style={
                  user.banner
                    ? { backgroundImage: `url(${user.banner})` }
                    : { background: `linear-gradient(120deg, hsl(${(i * 67 + 150) % 360} 45% 24%), hsl(${(i * 67 + 230) % 360} 50% 14%))` }
                }
              />
              <div className="person-body">
                <Avatar user={user} size={64} className="person-avatar" />
                <div className="person-name-row">
                  <div>
                    <h2>{user.display_name}</h2>
                    <span>@{user.username}</span>
                  </div>
                  {user.id === me.id && <span className="you-badge">you</span>}
                </div>
                <div className="person-meta">
                  <span>
                    <CalendarDays size={14} /> joined {formatDate(user.created_at)}
                  </span>
                  <span>
                    <UserRound size={14} /> local account
                  </span>
                </div>
              </div>
            </article>
          ))}
        </div>
      )}

      <div className="panel people-note">
        <Users size={18} />
        <p>
          signups are open while the panel is reachable. anyone on your home network can make an
          account. turn signups off in host settings when your crew is complete.
        </p>
      </div>
    </div>
  );
}

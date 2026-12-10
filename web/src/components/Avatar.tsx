import { useMemo } from "react";
import { initials } from "../lib/format";

export type AvatarUser = {
  display_name?: string;
  username?: string;
  avatar?: string;
};

export function Avatar({
  user,
  size = 40,
  className = "",
}: {
  user: AvatarUser | null | undefined;
  size?: number;
  className?: string;
}) {
  const name = user?.display_name || user?.username || "?";
  const hue = useMemo(() => {
    let h = 0;
    for (let i = 0; i < name.length; i++) h = (h * 31 + name.charCodeAt(i)) % 360;
    return h;
  }, [name]);

  if (user?.avatar) {
    return (
      <img
        src={user.avatar}
        alt={name}
        className={`avatar ${className}`}
        style={{ width: size, height: size }}
      />
    );
  }

  return (
    <span
      className={`avatar avatar-fallback ${className}`}
      style={{
        width: size,
        height: size,
        fontSize: Math.max(10, size * 0.34),
        background: `linear-gradient(145deg, hsl(${hue} 48% 32%), hsl(${(hue + 55) % 360} 55% 20%))`,
      }}
      aria-label={name}
    >
      {initials(name)}
    </span>
  );
}

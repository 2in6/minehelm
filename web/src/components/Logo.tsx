export function Logo({ compact = false }: { compact?: boolean }) {
  return (
    <span className="brand">
      <span className="brand-mark" aria-hidden="true">
        <svg viewBox="0 0 32 32" fill="none">
          <path d="M16 3.5 27 9.7v12.6L16 28.5 5 22.3V9.7L16 3.5Z" stroke="currentColor" strokeWidth="1.6" />
          <path d="m5 9.7 11 6.2 11-6.2M16 15.9v12.6" stroke="currentColor" strokeWidth="1.6" />
          <path d="m10.4 7 11 6.2v6.2" stroke="currentColor" strokeWidth="1.6" opacity=".5" />
        </svg>
      </span>
      {!compact && (
        <span className="brand-text">
          <strong>minehelm</strong>
          <small>local server panel</small>
        </span>
      )}
    </span>
  );
}

import { createContext, useCallback, useContext, useMemo, useState } from "react";
import { AlertTriangle, CheckCircle2, Info, X } from "lucide-react";
import { playSound } from "../lib/sound";

type ToastKind = "success" | "error" | "info";
type ToastItem = { id: number; message: string; kind: ToastKind };

type ToastContextValue = {
  push: (message: string, kind?: ToastKind) => void;
};

const ToastContext = createContext<ToastContextValue | null>(null);

export function useToast() {
  const ctx = useContext(ToastContext);
  if (!ctx) throw new Error("ToastContext missing");
  return ctx;
}

export function ToastProvider({ children }: { children: React.ReactNode }) {
  const [items, setItems] = useState<ToastItem[]>([]);

  const push = useCallback((message: string, kind: ToastKind = "info") => {
    const id = Date.now() + Math.random();
    playSound(kind === "success" ? "success" : kind === "error" ? "error" : "info");
    setItems((prev) => [...prev, { id, message, kind }]);
    window.setTimeout(() => {
      setItems((prev) => prev.filter((item) => item.id !== id));
    }, 4200);
  }, []);

  const value = useMemo(() => ({ push }), [push]);

  return (
    <ToastContext.Provider value={value}>
      {children}
      <div className="toast-stack">
        {items.map((item) => (
          <div className={`toast toast-${item.kind}`} key={item.id}>
            <span className="toast-icon">
              {item.kind === "success" ? (
                <CheckCircle2 size={17} />
              ) : item.kind === "error" ? (
                <AlertTriangle size={17} />
              ) : (
                <Info size={17} />
              )}
            </span>
            <span>{item.message}</span>
            <button
              className="toast-close"
              onClick={() => setItems((prev) => prev.filter((i) => i.id !== item.id))}
              aria-label="dismiss"
            >
              <X size={14} />
            </button>
          </div>
        ))}
      </div>
    </ToastContext.Provider>
  );
}

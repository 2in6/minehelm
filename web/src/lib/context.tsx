import { createContext, useContext } from "react";
import type { Prefs, Status, User } from "./types";

export type AppContextValue = {
  user: User;
  status: Status;
  setUser: (user: User) => void;
  updatePrefs: (patch: Partial<Prefs>) => Promise<void>;
  logout: () => Promise<void>;
};

export const AppContext = createContext<AppContextValue | null>(null);

export function useApp(): AppContextValue {
  const ctx = useContext(AppContext);
  if (!ctx) throw new Error("AppContext missing");
  return ctx;
}

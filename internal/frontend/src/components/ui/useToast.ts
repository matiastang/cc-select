import { createContext, useContext } from "react";
export type ToastKind = "info" | "success" | "error";

export interface ToastContextValue {
  toast: (t: { kind?: ToastKind; message: string; durationMs?: number }) => void;
}

export const ToastContext = createContext<ToastContextValue | null>(null);

export function useToast(): ToastContextValue {
  const ctx = useContext(ToastContext);
  if (!ctx) throw new Error("useToast must be used within ToastProvider");
  return ctx;
}

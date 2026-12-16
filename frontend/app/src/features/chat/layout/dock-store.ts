import { create } from "zustand";

export const DOCK_MIN = 320, DOCK_MAX = 560, DOCK_DEFAULT = 400;
const clamp = (w: number) => Math.min(DOCK_MAX, Math.max(DOCK_MIN, Math.round(w)));

function load(): { open: boolean; width: number } {
  try {
    const v = JSON.parse(localStorage.getItem("alpham.dock") ?? "{}") as { open?: boolean; width?: number };
    return { open: !!v.open, width: clamp(v.width ?? DOCK_DEFAULT) };
  } catch {
    return { open: false, width: DOCK_DEFAULT };
  }
}

type Dock = { open: boolean; width: number; conversationId: string | null;
  toggle: () => void; setWidth: (w: number) => void; setConversation: (id: string | null) => void };

export const useDock = create<Dock>((set, get) => {
  const save = () => localStorage.setItem("alpham.dock", JSON.stringify({ open: get().open, width: get().width }));
  return {
    ...load(),
    conversationId: null,
    toggle: () => { set((s) => ({ open: !s.open })); save(); },
    setWidth: (w) => { set({ width: clamp(w) }); save(); },
    setConversation: (id) => set({ conversationId: id }),
  };
});

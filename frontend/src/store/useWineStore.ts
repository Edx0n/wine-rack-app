import { create } from 'zustand';
import { persist } from 'zustand/middleware';
import { Wine } from '../types/wine';

interface WineState {
  wines: Wine[];
  addWine: (wine: Omit<Wine, 'id' | 'consumed'>) => void;
  consumeWine: (id: string, notes: string) => void;
}

export const useWineStore = create<WineState>()(persist((set) => ({
  wines: [],
  addWine: (wine) => set((state) => ({
    wines: [...state.wines, { ...wine, id: crypto.randomUUID(), consumed: false }]
  })),
  consumeWine: (id, notes) => set((state) => ({
    wines: state.wines.map((w) => w.id === id ? { ...w, consumed: true, tastingNotes: notes } : w)
  }))
}), { name: 'wine-storage' }));
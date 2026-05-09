import React from 'react';
import { useWineStore } from '../store/useWineStore';

export const WineList = () => {
  const wines = useWineStore((s) => s.wines.filter(w => !w.consumed));
  return (
    <div className="grid gap-4">
      {wines.map(w => (
        <div key={w.id} className="p-4 border rounded-lg bg-white shadow-sm">
          <h3 className="font-bold text-lg">{w.name} ({w.year})</h3>
          <p className="text-sm text-gray-600">{w.varietal} • {w.region}</p>
          <div className="mt-2 text-xs font-mono">Rack: {w.location} | Drink by: {w.drinkBy}</div>
        </div>
      ))}
    </div>
  );
};
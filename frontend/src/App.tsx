import { WineList } from './components/WineList';
import { useWineStore } from './store/useWineStore';

function App() {
  const wines = useWineStore(s => s.wines);
  const totalValue = wines.reduce((acc, w) => acc + (w.consumed ? 0 : w.price), 0);

  return (
    <div className="min-h-screen bg-slate-50 p-8">
      <header className="mb-8">
        <h1 className="text-3xl font-serif text-slate-900">Wine Rack</h1>
        <p className="text-slate-500">Total Cellar Value: ${totalValue.toLocaleString()}</p>
      </header>
      <main>
        <WineList />
      </main>
    </div>
  );
}
export default App;
import { createSignal } from 'solid-js';

export default function App() {
  const [count, setCount] = createSignal(0);

  return (
    <div>
      <h1>os-browser</h1>
      <p>Frontend scaffold placeholder.</p>
      <button onClick={() => setCount(count() + 1)}>count: {count()}</button>
    </div>
  );
}

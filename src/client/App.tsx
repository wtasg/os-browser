import AppHeader from './components/AppHeader';
import AppFooter from './components/AppFooter';

export default function App() {
  return (
    <div class="app-shell">
      <AppHeader />
      <main class="app-main">
        <p>Frontend shell — file browsing lands in a later step.</p>
      </main>
      <AppFooter />
    </div>
  );
}

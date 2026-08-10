import { WS_URL } from '../utils/config';

export default function AppHeader() {
  return (
    <header>
      <h1>os-browser</h1>
      <span data-testid="ws-url" class="ws-url">
        {WS_URL}
      </span>
    </header>
  );
}

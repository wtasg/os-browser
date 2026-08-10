// Delayed single-click vs double-click disambiguation (§45).
//
// Views whose rows navigate on a single click (search results, recent files)
// unmount on that click, so a second click of a double-click would land on a
// detached element and never fire the dblclick handler. The standard fix is to
// defer the single-click action briefly: if a double-click arrives within the
// delay window, cancel the pending navigation and run the open action instead.

export interface DelayedOpen {
  schedule(navigate: () => void): void;
  fire(open: () => void): void;
}

export function createDelayedOpen(delay = 250): DelayedOpen {
  let timer: ReturnType<typeof setTimeout> | null = null;
  return {
    schedule(navigate) {
      if (timer) {
        clearTimeout(timer);
      }
      timer = setTimeout(() => {
        timer = null;
        navigate();
      }, delay);
    },
    fire(open) {
      if (timer) {
        clearTimeout(timer);
        timer = null;
      }
      open();
    },
  };
}

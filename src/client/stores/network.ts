import { createStore } from 'solid-js/store';
import { api, ApiError } from '../services/api';
import type { BluetoothDevice, NetworkConnection, NetworkInterface, USBDevice } from '../types';

// Network data (§27, §45): interfaces, connections, bluetooth, usb.

export interface NetworkState {
  interfaces: NetworkInterface[];
  connections: NetworkConnection[];
  bluetooth: BluetoothDevice[];
  usb: USBDevice[];
  loading: boolean;
  error: string | null;
}

export interface NetworkStore {
  state: NetworkState;
  load(): Promise<void>;
}

export function createNetworkStore(client: typeof api = api): NetworkStore {
  const [state, setState] = createStore<NetworkState>({
    interfaces: [],
    connections: [],
    bluetooth: [],
    usb: [],
    loading: false,
    error: null,
  });

  function message(err: unknown): string {
    return err instanceof ApiError ? err.message : String(err);
  }

  let requestId = 0;

  async function load(): Promise<void> {
    const id = ++requestId;
    setState({ loading: true, error: null });
    try {
      const [interfaces, connections, bluetooth, usb] = await Promise.all([
        client.networkInterfaces(),
        client.networkConnections(),
        client.networkBluetooth(),
        client.networkUsb(),
      ]);
      if (id !== requestId) {
        return;
      }
      setState({
        // Collections are modeled as arrays (§16); coerce a null payload
        // (legacy/mock servers) to an empty array so empty subsystems render
        // their empty state instead of breaking.
        interfaces: interfaces ?? [],
        connections: connections ?? [],
        bluetooth: bluetooth ?? [],
        usb: usb ?? [],
        loading: false,
      });
    } catch (err) {
      if (id !== requestId) {
        return;
      }
      setState({ loading: false, error: message(err) });
    }
  }

  return { state, load };
}

export const networkStore = createNetworkStore();

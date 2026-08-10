import { createEffect, For, onCleanup, Show } from 'solid-js';
import type { JSX } from 'solid-js';
import { networkStore } from '../stores/network';
import { viewStore } from '../stores/view';
import { events } from '../services/websocket';
import type { NetworkInterface, USBDevice } from '../types';

// Network view (plan.md §16, §20, §45): structured Linux network/device
// information in four flat sections — Interfaces/LAN, Wi-Fi (derived from
// wireless interfaces), Bluetooth, and USB. Subsystems stay structured rather
// than being forced into filesystem components; the global view selector
// (List | Tree | Directory) has nothing hierarchical to switch here, exactly
// as with the flat Disks view. Missing subsystems render a clean empty state,
// unavailable fields render as —, never invented values. Refreshes on entry
// and on network.changed / usb.changed / bluetooth.changed events (§22).

function joinAddrs(addrs: string[] | null | undefined): string {
  return addrs && addrs.length > 0 ? addrs.join(', ') : '—';
}

function yesNo(flag: boolean): string {
  return flag ? 'Yes' : 'No';
}

function dash(value: string): string {
  return value || '—';
}

function wifiSignal(nic: NetworkInterface): string {
  return nic.signal_available ? `${nic.signal_dbm} dBm` : '—';
}

function wifiState(nic: NetworkInterface): string {
  return nic.connected ? 'Connected' : 'Not connected';
}

function Section(props: { title: string; empty: boolean; emptyText: string; children: JSX.Element }) {
  return (
    <section class="net-section">
      <h3 class="net-section-title">{props.title}</h3>
      {props.empty ? <p class="state-info net-empty">{props.emptyText}</p> : props.children}
    </section>
  );
}

export default function NetworkView() {
  const s = () => networkStore.state;

  // Load on view entry and stay fresh while visible: the backend poller emits
  // network.changed / usb.changed / bluetooth.changed when a subsystem's
  // observed state differs (§22). One reload covers all four collections.
  createEffect(() => {
    if (viewStore.state.page !== 'network') {
      return;
    }
    void networkStore.load();
    const offNetwork = events.on('network.changed', () => void networkStore.load());
    const offUsb = events.on('usb.changed', () => void networkStore.load());
    const offBluetooth = events.on('bluetooth.changed', () => void networkStore.load());
    onCleanup(() => {
      offNetwork();
      offUsb();
      offBluetooth();
    });
  });

  const wireless = () => s().interfaces.filter((nic) => nic.wireless);

  return (
    <div class="net-view">
      <Show when={s().loading && s().interfaces.length === 0 && s().usb.length === 0}>
        <p class="state-info">Loading…</p>
      </Show>
      <Show when={s().error}>
        {(error) => <p class="state-error">{error()}</p>}
      </Show>

      <Section
        title="Interfaces / LAN"
        empty={s().interfaces.length === 0}
        emptyText="No network interfaces found."
      >
        <div class="net-table" role="table" aria-label="Network interfaces">
          <div class="net-row net-header" role="row">
            <span>Interface</span>
            <span>Type</span>
            <span>MAC Address</span>
            <span>IPv4</span>
            <span>IPv6</span>
            <span>State</span>
          </div>
          <For each={s().interfaces}>
            {(nic) => (
              <div class="net-row" role="row">
                <span title={nic.name}>{dash(nic.name)}</span>
                <span>{dash(nic.type)}</span>
                <span title={nic.mac}>{dash(nic.mac)}</span>
                <span title={joinAddrs(nic.ipv4)}>{joinAddrs(nic.ipv4)}</span>
                <span title={joinAddrs(nic.ipv6)}>{joinAddrs(nic.ipv6)}</span>
                <span>{nic.up ? 'Up' : 'Down'}</span>
              </div>
            )}
          </For>
        </div>
      </Section>

      <Section
        title="Wi-Fi"
        empty={wireless().length === 0}
        emptyText="No wireless interfaces detected."
      >
        <div class="net-table" role="table" aria-label="Wi-Fi networks">
          <div class="net-row net-row-wifi net-header" role="row">
            <span>Interface</span>
            <span>SSID</span>
            <span>Connection state</span>
            <span>Signal</span>
          </div>
          <For each={wireless()}>
            {(nic) => (
              <div class="net-row net-row-wifi" role="row">
                <span>{dash(nic.name)}</span>
                <span title={nic.ssid}>{dash(nic.ssid || '')}</span>
                <span>{wifiState(nic)}</span>
                <span>{wifiSignal(nic)}</span>
              </div>
            )}
          </For>
        </div>
      </Section>

      <Section
        title="Bluetooth"
        empty={s().bluetooth.length === 0}
        emptyText="No Bluetooth devices detected."
      >
        <div class="net-table" role="table" aria-label="Bluetooth devices">
          <div class="net-row net-row-bt net-header" role="row">
            <span>Adapter</span>
            <span>Name</span>
            <span>Address</span>
            <span>Connected</span>
          </div>
          <For each={s().bluetooth}>
            {(bt) => (
              <div class="net-row net-row-bt" role="row">
                <span>{dash(bt.adapter)}</span>
                <span title={bt.name}>{dash(bt.name)}</span>
                <span title={bt.address}>{dash(bt.address)}</span>
                <span>{yesNo(bt.connected)}</span>
              </div>
            )}
          </For>
        </div>
      </Section>

      <Section
        title="USB"
        empty={s().usb.length === 0}
        emptyText="No USB devices detected."
      >
        <div class="net-table" role="table" aria-label="USB devices">
          <div class="net-row net-row-usb net-header" role="row">
            <span>Bus</span>
            <span>Device</span>
            <span>Name</span>
            <span>Vendor</span>
          </div>
          <For each={s().usb}>
            {(device: USBDevice) => (
              <div class="net-row net-row-usb" role="row">
                <span>{dash(device.bus)}</span>
                <span>{dash(device.device)}</span>
                <span title={device.name}>{dash(device.name)}</span>
                <span title={device.vendor}>{dash(device.vendor)}</span>
              </div>
            )}
          </For>
        </div>
      </Section>
    </div>
  );
}

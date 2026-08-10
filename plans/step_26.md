# Step 26: Network View

## Objective

Implement the Network view presenting Linux network/device information.

## References

- plan.md: §16 (Network Information), §20 (Network Page), §45 (Network and Disk Views)

## Prerequisites

- plans/step_17.md (network store), plans/step_16.md (services)

## Tasks

1. `views/NetworkView.tsx`:
   - Load `/api/network/interfaces`, `/connections`, `/bluetooth`, `/usb` (lazily or on view entry).
   - Sections:
     - **Interfaces/LAN**: name, MAC, IPv4, IPv6, state, link info (plan.md §16).
     - **Wi-Fi**: interface, SSID, connection state, signal where available.
     - **Bluetooth**: adapter, connected devices where available.
     - **USB**: connected devices discoverable without elevated privileges.
   - Use the global view selector where the structured data fits (plan.md §45); keep data structured, don't force into filesystem components.
   - Unavailable fields render as empty/null — never invented values (plan.md §16).
   - Refresh on `network.changed`, `usb.changed`, `bluetooth.changed` (plan.md §22).
   - Empty subsystems show a clean empty/disabled state (plan.md §41 — app must not break).

## Acceptance Criteria

- Network page shows interfaces, Wi-Fi, Bluetooth, USB where available.
- Missing subsystems degrade to clean empty states.
- Global view modes apply where the model fits.
- No network-modifying actions exist (read-only information only).

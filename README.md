# Liberty Studio

**Desktop 1.1.0 · Linux and Windows x64**

[Download Linux](https://github.com/st0nes0up/Liberty-Studio/releases/download/v1.1.0/Liberty-Studio-linux-x64.tar.gz) · [Download Windows](https://github.com/st0nes0up/Liberty-Studio/releases/download/v1.1.0/Liberty-Studio-windows-x64.exe) · [Release notes and checksums](https://github.com/st0nes0up/Liberty-Studio/releases/tag/v1.1.0)

Connect both earbuds, launch the app and choose **Read earbuds**. Battery, noise control and EQ use the existing Bluetooth connection. No firmware installation is needed for these controls. If you already have Liberty Studio firmware 1.0.0, keep it.

![Liberty Studio with sample battery readings and an example device address](screenshot.png)

## Listening controls

- **Battery** shows both earbuds in 20% steps and the last known case charge. After the first read, the visible tab checks every minute. Keep one controller open at a time.
- **Noise control** switches immediately between ANC, Off and Transparency. Adaptive adjusts automatically. Buttons 1–5 select manual ANC from lightest to strongest.
- **Equalizer** adjusts eight bands from 100 Hz to 12.8 kHz in 0.1 dB steps within ±6 dB. **My EQ** loads the included −4, −1, 0, 0, +2, +3, −6, 0 dB curve. **Previous** loads a second fixed tuning. **Flat** zeros all bands. **Read EQ** discards your draft. **Apply EQ** sends the curve and checks it against a fresh reading. Disable HearID first.

## Optional microphone firmware

Double-tap either earbud to mute the call microphone. Double-tap again to unmute. The gesture and voice prompts run on the earbuds, so the computer can be disconnected after setup.

**Soundcore Liberty 4 NC only · A3947 · 04.88 on both earbuds · build 55f8fd0c-best2500p_ibrt**

Version 1.0.0 was installed and verified on **one pair** using the Linux x64 build. Matching version and build strings cannot establish bootloader or hardware compatibility. An interrupted or incompatible update can permanently disable either or both earbuds. There is no recovery function. **Liberty 5, 5 Pro, 5 Pro Max and all other models are unsupported.**

All 15 custom voice prompts use a female voice, including “Mic muted” and “Mic unmuted”. Choose Original or Bright, or turn off spoken mute feedback. Single taps keep media control in the additional hands-free states where the original firmware ignored them.

## Bluetooth microphone status

1.0.0 sends the earbuds’ mute state over the Bluetooth Hands-Free Profile (HFP) without a companion app. Compatible systems can update their microphone mute indicator. This feature affects the earbud call microphone. It cannot silence a different mic selected by your operating system or meeting software.

- **Windows** documents [headset mute signaling](https://learn.microsoft.com/en-us/windows-hardware/design/accessory-guidelines/bluetooth-accessory-guidelines-classic-audio#hf-microphone-mute-action). Endpoint behavior depends on your Bluetooth driver.
- **Linux** may change microphone gain, keep its separate software mute flag unchanged or ignore the message. The Linux download includes an [optional WirePlumber integration](linux-hfp/README.md) for a matching PipeWire build. See [PipeWire’s HFP implementation](https://github.com/PipeWire/pipewire/blob/1.6.12/spa/plugins/bluez5/backend-native.c#L1385-L1394).
- **Other systems and meeting apps** may display a different state. Test with your intended host and call software.

If both HFP connections are active, 1.0.0 skips host signaling to avoid changing the wrong device. A muted reconnect reports mute again while the earbud state is retained. Reconnection alone never sends an unmute. On explicit unmute, 1.0.0 uses the latest nonzero HFP gain received during this connection, or 8 of 15 if unknown. A host that interprets this as gain may change your recording level. An independent host mute can remain active. Power cycling can reset on-bud state.

## Optional firmware download

Only for custom gestures and microphone features. Download [Liberty-Studio-1.0.0.ota](https://github.com/st0nes0up/Liberty-Studio/releases/download/v1.0.0/Liberty-Studio-1.0.0.ota) from the [firmware release](https://github.com/st0nes0up/Liberty-Studio/releases/tag/v1.0.0). Both desktop builds use this file. The app checks its hash before transfer. Binaries are unsigned.

## Install

For listening controls only, stop after step 3. Steps 4–7 install optional custom firmware and carry a risk of permanent damage.

1. Pair and connect the earbuds through your computer’s Bluetooth settings. Use their original name, **soundcore Liberty 4 NC**. Disconnect other hosts and close the Soundcore app. Fully charge both buds and the case.
2. Run the Windows EXE or extract the Linux archive and run `./Liberty-Studio`. Linux needs BlueZ with `bluetoothctl devices Paired`, RFCOMM and `xdg-open`. Both versions open a local browser window. No phone, account, Python or Go installation is needed.
3. Choose **Read earbuds**. Export your profile if you want to keep a supported mapping. The settings editor displays 1.0.0 defaults for an unsupported table.
4. Seat both buds firmly in the open, USB-powered case. Select the downloaded OTA, choose **Install / Reflash firmware** and check the selected pair before confirming. The app requires at least three of five bars per bud to start.
5. Keep the computer awake, leave the case open and wait for the transfer and reboot. If the connection drops during installation, wait for the buds to restart before checking their state. The app never retries installation automatically.
6. Reconnect and **Read earbuds**. Stock and Liberty Studio both show 04.88. An acknowledgement confirms that the update request was accepted. It cannot verify the running code. After an acknowledged install and restart, choose **Use 1.0.0 defaults**, check **I installed 1.0.0 on this pair**, then **Apply settings**. This replaces the button table, including solo assignments. Further settings changes need only **Apply settings**.
7. Test on a private call with the **earbud microphone** selected. Have the other end confirm silence and restored audio. If mute fails, use the call app’s own mute. Do not rely on a voice prompt alone for privacy.

## Default controls

| Gesture | Left | Right |
|---|---|---|
| Single tap | Play / pause | Play / pause |
| Double tap | Toggle mic | Toggle mic |
| Hold | Speak left, right and case battery | Cycle ANC / off |
| Triple tap | Previous track | Next track |

Incoming call actions retain priority. Mute silences the Bluetooth call audio sent through the CVSD and mSBC encoders. It doesn't control a laptop mic or update a meeting app’s mute icon. Other audio paths are unverified. Battery levels are estimates and the case value may be stale. Split mode assigns mute to the left and unmute to the right. Voice options include Original, Bright and silent mute changes.

The desktop app serves its UI on loopback. Close the tab when done. The server exits after about four minutes without a heartbeat when idle. Profiles contain the gesture table only. A vendor firmware update may replace these changes.

## Verification and source

Desktop 1.1.0 was tested against one Linux Bluetooth pair for status, EQ and Adaptive ANC. Manual levels and mode selection have automated packet tests. The Windows executable was launched under Wine with simulated device responses. Physical Windows Bluetooth is untested. The A3947 packet layout and EQ compensation parameters were checked against [OpenSCQ30 v2.13.0](https://github.com/Oppzippy/OpenSCQ30/tree/v2.13.0/lib/src/devices/soundcore/a3947). The desktop app uses its own Go Bluetooth implementation.

The 1.0.0 image passed offline installation, bootloader and ARM gesture tests. Run `python3 test_hfp.py /path/to/stock.ota` in the firmware folder after building with the Unicorn Python module installed. The test stops at the hands-free command queue and cannot confirm delivery. The Linux app transferred all 41 segments of 1.0.0 to an A3947 pair. After reboot, 215,640 bytes across 854 ranges matched the image on the active earbud, including all control code and both voice banks. The Bluetooth status feature was verified on Linux with the optional plugin on the prior build. Double taps changed the OS mute flag while the microphone gain stayed at 100%. Windows Bluetooth transfer remains untested.

Run `./release.sh` with Go 1.23 or later and GNU tar. Use `TEST_OTA=/path/to/Liberty-Studio-1.0.0.ota go test -count=1 ./...` to exercise the packet tests against the release image. The read-only `--check` option requires exactly one paired Liberty 4 NC.

To reproduce the firmware with your own original 04.88 package, install Python 3, FFmpeg, Clang, LLD and LLVM tools. From the firmware directory run `./build.sh` followed by `python3 package.py /path/to/stock.ota`. The builder checks the input digest. Tool versions can affect output. The public installer accepts only the release digest.

Unofficial community project. No affiliation with Soundcore or Anker. The OTA contains modified vendor firmware. The original firmware and trademarks belong to their respective owners.

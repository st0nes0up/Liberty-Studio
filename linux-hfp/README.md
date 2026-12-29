# Optional Linux microphone indicator

On the tested system, PipeWire 1.6.12 interpreted incoming HFP microphone mute messages as gain changes and missed them in stereo mode. This optional user-level Bluetooth plugin translates those messages into a separate mute flag on the Liberty 4 NC source. It keeps the host’s configured gain and preserves an independent software mute. It runs inside WirePlumber and works without the desktop app. The rest of Liberty Studio works without this plugin.

The prebuilt plugin targets the specific Arch Linux x86-64 PipeWire build identified by `original.sha256`, with WirePlumber 0.5.19 and systemd user services. The installer refuses a different PipeWire binary. All Bluetooth audio in your user session uses this plugin when enabled, although only the selected Bluetooth address gets the mute behavior. Installation or removal briefly interrupts audio. Close calls first. No root privileges are needed.

1. Extract the Linux app archive, then open a terminal in the extracted folder.
2. Run `bluetoothctl devices Paired` to find your Liberty 4 NC address.
3. Run `./linux-hfp/configure AA:BB:CC:DD:EE:FF` using your own address.
4. Select the earbuds as the input. Run `wpctl get-volume @DEFAULT_AUDIO_SOURCE@` before and after each double tap. Look for the MUTED flag. A separate software mute stays in force after unmuting the buds.

To disable and return to the stock plugin, run `./linux-hfp/configure remove`. This removes the service override and restarts WirePlumber. The files under `~/.local/share/liberty-studio/linux-hfp` can then be removed. The override uses a checksum check at service start. A changed system plugin falls back to the system version. Recheck after package upgrades.

## Building the plugin

Apply `pipewire-1.6.12.patch` to a clean [PipeWire 1.6.12](https://github.com/PipeWire/pipewire/tree/1.6.12) checkout. Use the same libraries and development dependencies as your distribution’s PipeWire build. From that checkout run the following, using the path of this directory for LIBERTY_HFP.

```sh
patch -p1 < "$LIBERTY_HFP/pipewire-1.6.12.patch"
meson setup build --prefix=/usr --libdir=lib --buildtype=release -Dbluez5=enabled '-Dsession-managers=[]' -Ddocs=disabled -Dtests=disabled
ninja -C build spa/plugins/bluez5/libspa-bluez5.so
cp build/spa/plugins/bluez5/libspa-bluez5.so "$LIBERTY_HFP/"
```

See COPYING and credits.txt for PipeWire licensing. The Linux app archive includes this folder when the plugin has been built.

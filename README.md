# videorate

videorate adapts a live video encoder to the capacity of a Linux wireless link. When frame failures or viewer queueing rise, it lowers the bitrate quickly. After the link recovers it increases the bitrate in steps. All viewers of the same camera share one encoder, so the most constrained observed route limits the bitrate.

## Install

Download the Linux archive for your CPU and verify it against the release’s SHA256SUMS, or install from source with Go 1.22 or newer. [Releases](https://github.com/OpenMANET/videorate/releases)

```sh
go install github.com/OpenMANET/videorate@v0.1.1
```

## Try it on a Linux Wi-Fi link

Use an interface that reports peer transmit counters through `iw dev wlan0 station dump`. The example observes a MediaMTX Raspberry Pi camera named `camera`, limits the target to 250–1500 kbit/s, and writes its decisions to a local file.

```sh
videorate -iface wlan0 -api 127.0.0.1:9997 -path camera -rpicamera \
  -min 250 -max 1500 -start 500 -dry-run -no-queue-check -status ./videorate.json
```

Remove `-dry-run` to apply changes. With `-managed-camera`, the controller reads the camera’s configured bitrate and restores it on graceful shutdown if it still owns the current setting. MediaMTX needs its v3 control API enabled. Live camera updates require a build that applies `rpiCameraBitrate` while the camera is running. The OpenMANET MediaMTX package supplies that integration.

By default, the controller also measures increases in IPv4 viewer round-trip delay using video-marked ICMP. This requires permission to open a raw socket (`CAP_NET_RAW` on Linux). Use `-no-queue-check` for station-counter-only operation. The status JSON includes the target bitrate and the reason for the decision. Run `videorate -help` for all options.

## Hardware and software H.264 encoders

videorate sets a target bitrate. The camera service selects the encoder that compresses the frames. With the OpenMANET MediaMTX package, the Raspberry Pi camera defaults to the Pi’s hardware H.264 encoder. On builds that also include libx264, the CPU can encode the same camera stream in software. Both backends accept live bitrate updates through the same MediaMTX API and use the same videorate command.

On an OpenWrt node with the OpenMANET camera package installed, check for software encoder support and read the current selection:

```sh
test -f /usr/share/mediamtx/software-h264 && echo "Software H.264 available"
uci -q get openmanet_video.playback.hardware_acceleration
```

A value of `1` selects hardware. On a build with software H.264 available, select libx264 with:

```sh
uci set openmanet_video.playback.hardware_acceleration='0'
uci commit openmanet_video
```

The choice takes effect the next time the camera source starts. Set the value back to `1` and commit to select hardware again. When building the OpenWrt package, enable both libcamera and `CONFIG_BUILD_PATENTED=y` to include libx264. [MediaMTX package recipe](https://github.com/OpenMANET/packages/blob/1956bff2b60d13f09be0fd37bca74bbc252d0834/multimedia/mediamtx/Makefile)

On other Linux systems, an encoder that implements the uas-x264enc control protocol can receive commands over loopback UDP. Omit `-rpicamera` and set `-control-port` to the encoder’s listening port (default `5601`). The controller sends `bitrate <kbit/s>` to change the target and `idr` to request a keyframe when a viewer joins.

## BATMAN and OpenWrt

For BATMAN-adv, use `-iface auto` (the default) to follow each viewer’s next hop. This mode uses `batctl`, `ip`, and `iw`. Select a mesh interface with `-mesh` (default `bat0`). A named Wi-Fi interface uses its busiest station and needs only `iw` for link measurements. The executable has no UCI, procd or OpenMANET daemon dependency.

On OpenWrt the camera package installs the command as `openmanet-videorate` and supplies the service options. For an outbound SRT caller in managed-camera mode, `-push-status` can point to its JSON status file. The controller uses fresh records with matching path, state `Sending`, an IPv4 `remoteAddr` including port, and Unix seconds in `updated`.

## Development

Run `make lint test build` on Linux. Tests cover bitrate decisions, queue delay, mesh next-hop changes, multiple viewers sharing an encoder, camera profile changes, MediaMTX API calls, and reference decision vectors. The standalone CLI test simulates a degraded Wi-Fi link and checks both the encoder command and bitrate restoration at shutdown.

GitHub Actions runs the tests on changes. Pushing a version tag runs the tests again and publishes Linux binaries, the source archive, and checksums with GoReleaser. The controller and reference fixtures originated in the [OpenMANET packages camera work](https://github.com/OpenMANET/packages/pull/39). See [LICENSE](LICENSE).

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

Remove `-dry-run` to apply changes. With `-managed-camera`, the controller reads the camera’s configured bitrate and restores it on graceful shutdown if it still owns the current setting. MediaMTX needs its v3 control API enabled. Live camera updates require a build that applies `rpiCameraBitrate` while the camera is running. The OpenMANET MediaMTX package supplies that integration. Another encoder can accept the local UDP control protocol used by uas-x264enc: omit `-rpicamera` and use `-control-port` for its loopback port. It accepts `bitrate <kbit/s>` and `idr` messages.

By default, the controller also measures increases in IPv4 viewer round-trip delay using video-marked ICMP. This requires permission to open a raw socket (`CAP_NET_RAW` on Linux). Use `-no-queue-check` for station-counter-only operation. The status JSON includes the target bitrate and the reason for the decision. Run `videorate -help` for all options.

## BATMAN and OpenWrt

For BATMAN-adv, use `-iface auto` (the default) to follow each viewer’s next hop. This mode uses `batctl`, `ip`, and `iw`. Select a mesh interface with `-mesh` (default `bat0`). A named Wi-Fi interface uses its busiest station and needs only `iw` for link measurements. The executable has no UCI, procd or OpenMANET daemon dependency.

On OpenWrt the camera package installs the command as `openmanet-videorate` and supplies the service options. For an outbound SRT caller in managed-camera mode, `-push-status` can point to its JSON status file. The controller uses fresh records with matching path, state `Sending`, an IPv4 `remoteAddr` including port, and Unix seconds in `updated`.

## Development

Run `make lint test build` on Linux. Tests cover bitrate decisions, queue delay, mesh next-hop changes, multiple viewers sharing an encoder, camera profile changes, MediaMTX API calls, and reference decision vectors. The standalone CLI test simulates a degraded Wi-Fi link and checks both the encoder command and bitrate restoration at shutdown.

GitHub Actions runs the tests on changes. Pushing a version tag runs the tests again and publishes Linux binaries, the source archive, and checksums with GoReleaser. The controller and reference fixtures originated in the [OpenMANET packages camera work](https://github.com/OpenMANET/packages/pull/39). See [LICENSE](LICENSE).

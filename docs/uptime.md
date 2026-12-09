# Uptime

Floki reads the monitors from the Prometheus metrics of Uptime Kuma (`GET /metrics`, with the API key as the
password of Basic auth). Uptime Kuma has no other API for its monitors that works with an API key.

## A monitor is missing, or shows without its tag

Uptime Kuma 2 decides which tag labels `/metrics` can have **when it starts**. A tag that is created after that
isn't in this list. When a monitor carries such a new tag, every update of its metrics fails with

```
[PROMETHEUS] ERROR: Caught error Error: Added label "DENTAL" is not included in initial labelset
```

and the monitor is left out of `/metrics`. This is a known bug of Uptime Kuma
([louislam/uptime-kuma#6470](https://github.com/louislam/uptime-kuma/issues/6470)).

How it looks: a monitor that was created before it got the new tag shows up in Floki without a tag. Once that
monitor restarts in Uptime Kuma (saving it in the edit page does that), its old metrics are removed and the new
ones can't be written, so the monitor disappears from Floki. A monitor that is created with the new tag can be
missing from the start.

What to do:

1. Restart Uptime Kuma (its container). After the restart it knows the new tag, and the monitors that carry it are
   in `/metrics` again, with their tag.
2. Floki needs no change and no setting. It shows every monitor that `/metrics` has, and groups them by any tag.

Floki can't fix this on its side with the API key: the monitor simply isn't in the answer of Uptime Kuma. It also
can't bring the monitor back from its own history (`monitor_checks`), because that history only keeps the ID and the
status of a monitor, not its name or tags, and a paused monitor is left out of `/metrics` in the same way.

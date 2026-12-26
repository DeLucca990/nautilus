# The system module

`internal/system/`: the disk the media is on, and the host's uptime. Tool
reference: [tools/SYSTEM.md](../tools/SYSTEM.md).

This is the only collector that reads the machine directly rather than talking to
a service, through [gopsutil](https://github.com/shirou/gopsutil).

---

## One disk, named

`MEDIA_ROOT` is a folder, and `statfs` on it answers for the filesystem it is on.
There is no listing of mountpoints, so nothing has to be filtered out and nothing
of the host's has to be visible except that folder. Radarr and Sonarr report the
free bytes of their root folders but no total, so neither can say 90% full; this
is what can.

### A dead mount must not take the call with it

`statfs` on an unreachable NFS or SMB mount blocks **in the kernel**. It ignores
context cancellation — a `ctx` deadline cannot interrupt a syscall that is not
looking at it — so the usual pattern of passing a context down does nothing.

The wait is therefore abandoned after 2s, and reported as an error, rather than
holding the call open.

### Inode exhaustion is a separate axis

A filesystem can fail with `no space left on device` while `df` shows free bytes,
because it ran out of inodes instead. Nothing in a byte-oriented reading hints at
this, so inode usage is collected alongside and warned on above 80%.

This is also the clearest example of the rule in
[ARCHITECTURE §1](../ARCHITECTURE.md#1-layout): the warning is computed in the
collector, not in the renderer, so the overview and the digest get it too.

---

## Uptime

No tool returns it. The digest reads it to tell a reboot, which restarts every
container at once and is one line, from a container that restarted on its own.

---

## In a container

`compose.yml` mounts `MEDIA_ROOT` read-only **at the same path** it has on the
host, so the variable means one thing on both sides and `statfs` through the bind
mount answers for the host's filesystem. `/proc/uptime` is not namespaced, so it
is already the host's.

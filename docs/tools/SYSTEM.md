# Media disk

One read-only tool, registered when `MEDIA_ROOT` names the folder the media is
kept in. It measures the disk that folder is on and nothing else about the
machine: host, CPU, memory and systemd are not this bot's subject. Design notes:
[docs/modules/system.md](../modules/system.md).

| Tool | Input | What it answers |
| --- | --- | --- |
| `system_disk_usage` | — | how full the media disk is, in bytes and in inodes |

## Configuration

| Variable | |
| --- | --- |
| `MEDIA_ROOT` | the folder on the host, e.g. `/home/ubuntu/media`. Unset, there is no disk tool, and the overview and the digest say nothing about disks. `compose.yml` falls back to `/home/ubuntu/media` |

One path is enough where downloads and library share a filesystem, which is what
lets Radarr and Sonarr import with hardlinks. A second disk mounted *below* that
folder is not measured.

---

## `system_disk_usage`

No parameters.

```
Path                Size  Used  Avail  Use%  Inodes%
/home/ubuntu/media  916G  871G    45G   95%      92%

warning: /home/ubuntu/media is at 92% inode usage (54983168 of 59768832) — it can fail
with "no space left on device" even with free space
```

- **Inode exhaustion.** A filesystem can fail with `no space left on device`
  while still showing free bytes. Above 80% inode usage this warns. `-` means
  the filesystem has no fixed number of them.
- **Hung network mounts.** `statfs` on an unreachable NFS/SMB mount blocks in
  the kernel and ignores context cancellation. A 2s timeout turns that into an
  error instead of a call that never returns.
